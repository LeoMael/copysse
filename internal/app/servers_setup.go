package app

import (
	"context"
	"fmt"
	"strings"

	"copysse/internal/domain"
)

// PassSudo es la contraseña de sudo del administrador (`server setup`).
const PassSudo = "sudo"

// DefaultServerUser es el usuario dedicado que crea `server setup`.
const DefaultServerUser = "copysse"

// Confirmaciones de `server setup`.
const (
	ConfirmServerSetup = "server_setup" // ejecutar la preparación como root (peligro)
	ConfirmCreateKey   = "create_key"   // crear la llave ssh dedicada
)

// ServerSetupRequest es `copysse server setup ADMIN@HOST`.
type ServerSetupRequest struct {
	Admin   string // destino ssh del administrador (con sudo)
	User    string // usuario dedicado ("" = copysse)
	Name    string // nombre del servidor en copysse ("" = el del equipo)
	KeyPath string // llave ssh local ("" = la dedicada o la de ssh por defecto)
	HubDir  string
	Default bool
}

// ServerSetupPreview es lo que se hará como root antes de confirmarlo.
type ServerSetupPreview struct {
	Admin     string
	Target    string // usuario dedicado@equipo
	User      string
	Key       *SSHKey // nil si se va a crear
	CreateKey bool
	Sudo      string
	Command   string
}

func (*ServerSetupPreview) isPreview() {}

// ServerSetupResult resume lo que hizo `server setup`.
type ServerSetupResult struct {
	Server     domain.Server // el registrado, con el usuario dedicado
	Preview    *ServerSetupPreview
	Facts      *ProvisionFacts
	KeyCreated bool
	Key        SSHKey
	Registered *ServerAddResult // nil si ya estaba registrado igual
	Existing   bool             // el servidor ya estaba registrado con ese destino
	Warnings   []domain.Warning
}

// Setup prepara en el servidor un usuario Unix dedicado para copysse (sin
// contraseña, sin sudo, con la llave de este equipo y el almacén 0700) con
// UNA conexión como administrador, y registra el servidor con ese usuario:
// a partir de ahí nada usa al administrador. Es idempotente: si el usuario
// ya existe, solo revisa y repara permisos y la llave.
func (s *Servers) Setup(ctx context.Context, req ServerSetupRequest, c Confirmer) (*ServerSetupResult, error) {
	if s.d.Provisioner == nil || s.d.SSHKeys == nil {
		return nil, fmt.Errorf("%w: a Servers le falta Provisioner o SSHKeys", ErrMisconfig)
	}
	admin, srv, err := setupTargets(req)
	if err != nil {
		return nil, err
	}
	key, err := s.d.SSHKeys.FindKey(ctx, req.KeyPath)
	if err != nil {
		return nil, err
	}
	sudo, err := s.d.Provisioner.SudoMode(ctx, admin)
	if err != nil {
		return nil, err
	}
	if sudo == SudoNone {
		return nil, fmt.Errorf("%w: %s no es root ni tiene sudo", ErrEnvIncomplete, admin.Target)
	}
	preq := ProvisionRequest{User: userOf(req), HubDir: hubRel(srv.Hub()), Sudo: sudo, PublicKey: "ssh-ed25519 …"}
	if key != nil {
		preq.PublicKey = key.Public
	}
	pv := &ServerSetupPreview{Admin: admin.Target, Target: srv.Target, User: preq.User, Key: key, CreateKey: key == nil,
		Sudo: sudo, Command: s.d.Provisioner.Describe(admin, preq)}
	if err := gateAsk(ctx, c, pv, setupConfirmations(pv)...); err != nil {
		return nil, err
	}
	return s.runSetup(ctx, admin, srv, preq, pv)
}

func setupConfirmations(pv *ServerSetupPreview) []domain.Confirmation {
	var out []domain.Confirmation
	if pv.CreateKey {
		out = append(out, domain.Confirmation{ID: ConfirmCreateKey,
			Text: "No hay llave ssh en este equipo. ¿Crear la llave dedicada ~/.ssh/copysse_ed25519?"})
	}
	return append(out, domain.Confirmation{ID: ConfirmServerSetup, Danger: true, Text: fmt.Sprintf(
		"Se ejecutará como root en %s la orden de arriba: crea o repara el usuario %s. ¿Seguir?", pv.Admin, pv.User)})
}

func (s *Servers) runSetup(ctx context.Context, admin, srv domain.Server, preq ProvisionRequest, pv *ServerSetupPreview) (*ServerSetupResult, error) {
	res := &ServerSetupResult{Preview: pv}
	key := pv.Key
	if key == nil {
		k, err := s.d.SSHKeys.CreateKey(ctx)
		if err != nil {
			return nil, fmt.Errorf("crear la llave ssh: %w", err)
		}
		key, res.KeyCreated = k, true
		preq.PublicKey = k.Public
	}
	res.Key, srv.Identity = *key, key.Private
	res.Server = srv
	pass := ""
	if preq.Sudo == SudoPassword {
		p, err := s.d.Passphrases.Passphrase(ctx, PassSudo, false)
		if err != nil {
			return nil, err
		}
		pass = p
	}
	facts, err := s.d.Provisioner.Provision(ctx, admin, preq, pass)
	if err != nil {
		return nil, err
	}
	res.Facts, res.Warnings = facts, setupWarnings(facts, preq.User)
	return res, s.register(ctx, srv, res)
}

// register da de alta el servidor con el usuario dedicado (la conexión con
// la llave se comprueba ahí) o, si ya estaba igual, no hace nada.
func (s *Servers) register(ctx context.Context, srv domain.Server, res *ServerSetupResult) error {
	list, err := s.d.Repo.ListServers(ctx)
	if err != nil {
		return err
	}
	for _, o := range list {
		if o.Name != srv.Name {
			continue
		}
		if o.Target != srv.Target {
			return usageError("ya hay un servidor %s con otro destino (%s); elige otro nombre con --name", o.Name, o.Target)
		}
		res.Existing = true
		if o.Identity != srv.Identity {
			o.Identity = srv.Identity
			return s.d.Repo.SaveServer(ctx, o)
		}
		return nil
	}
	added, err := s.Add(ctx, ServerAddRequest{Server: srv})
	res.Registered = added
	return err
}

func setupWarnings(f *ProvisionFacts, user string) []domain.Warning {
	var out []domain.Warning
	if f.HasSudo {
		out = append(out, domain.Warning{Code: WarnServerSudo, Text: fmt.Sprintf("PELIGRO: %s puede usar sudo en el "+
			"servidor; un agente que corra allí podría usarlo. Quítale los permisos de sudo.", user)})
	}
	if !f.PasswordLocked {
		out = append(out, domain.Warning{Code: domain.WarnGeneric, Text: fmt.Sprintf("no se pudo comprobar que %s no "+
			"tenga contraseña: revísalo con «sudo passwd -S %s»", user, user)})
	}
	switch f.Linger {
	case "failed":
		out = append(out, domain.Warning{Code: domain.WarnGeneric, Text: "no se pudo activar «loginctl enable-linger»: " +
			"tmux podría cerrarse al salir (hará falta para pasar el trabajo)"})
	case "na":
		out = append(out, domain.Warning{Code: domain.WarnGeneric, Text: "el servidor no tiene loginctl: no se activó linger " +
			"(si usa systemd-logind, tmux podría cerrarse al salir)"})
	}
	return out
}

// WarnServerSudo: el usuario del servidor puede usar sudo (peligro).
const WarnServerSudo = "server_sudo"

// setupTargets valida y deriva el administrador y el servidor dedicado.
func setupTargets(req ServerSetupRequest) (domain.Server, domain.Server, error) {
	if err := domain.ValidSSHTarget(req.Admin); err != nil {
		return domain.Server{}, domain.Server{}, usageError("%v", err)
	}
	user := userOf(req)
	if err := domain.ValidUnixUser(user); err != nil {
		return domain.Server{}, domain.Server{}, usageError("%v", err)
	}
	host := req.Admin[strings.LastIndex(req.Admin, "@")+1:]
	name := req.Name
	if name == "" {
		name = serverNameFor(host)
	}
	srv := domain.Server{Name: name, Target: user + "@" + host, HubDir: req.HubDir, Default: req.Default}
	if err := srv.Validate(); err != nil {
		return domain.Server{}, domain.Server{}, usageError("%v (elige otro nombre con --name)", err)
	}
	if strings.HasPrefix(srv.Hub(), "/") {
		return domain.Server{}, domain.Server{}, usageError("con server setup el almacén va dentro de la carpeta del usuario (~/…)")
	}
	return domain.Server{Name: name, Target: req.Admin}, srv, nil
}

func userOf(req ServerSetupRequest) string {
	if req.User == "" {
		return DefaultServerUser
	}
	return req.User
}

// serverNameFor es un nombre de servidor válido a partir del equipo.
func serverNameFor(host string) string {
	host = strings.ToLower(strings.Trim(host, "[]"))
	if i := strings.IndexByte(host, '.'); i > 0 {
		host = host[:i]
	}
	var b strings.Builder
	for _, r := range host {
		switch {
		case r >= 'a' && r <= 'z', r >= '0' && r <= '9':
			b.WriteRune(r)
		default:
			b.WriteByte('-')
		}
	}
	n := strings.Trim(b.String(), "-")
	if len(n) > 32 {
		n = n[:32]
	}
	if n == "" {
		return "servidor"
	}
	return n
}

// hubRel es la carpeta del almacén relativa a la del usuario.
func hubRel(hub string) string {
	return strings.TrimPrefix(strings.TrimPrefix(hub, "~/"), "/")
}
