package app

import (
	"context"
	"errors"
	"fmt"
	"path"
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
	// ConfirmAdoptUser: --adopt, usar una cuenta que ya existe y no creó
	// copysse (peligro).
	ConfirmAdoptUser = "adopt_user"
)

// Errores de la cuenta del servidor en `server setup` (docs/SERVIDOR.md §14).
// En los dos casos el servidor no toca nada.
var (
	// ErrForeignUser: la cuenta ya existe y no la creó copysse (sin --adopt).
	ErrForeignUser = errors.New("ya existe en el servidor y no la creó copysse")
	// ErrUnsafeUser: la cuenta nunca puede ser la dedicada (root, del
	// sistema, el administrador, con contraseña o con forma de hacerse root).
	ErrUnsafeUser = errors.New("no puede ser el usuario dedicado de copysse")
	// ErrStillRoot: después de repararla, la cuenta sigue pudiendo hacerse
	// root (su grupo principal, una regla de sudo o de doas que la nombra).
	// Va siempre con ErrUnsafeUser, y el servidor no se registra.
	ErrStillRoot = errors.New("sigue pudiendo hacerse root después de repararla")
)

// ServerSetupRequest es `copysse server setup ADMIN@HOST`.
type ServerSetupRequest struct {
	Admin   string // destino ssh del administrador (con sudo)
	User    string // usuario dedicado ("" = copysse)
	Name    string // nombre del servidor en copysse ("" = el del equipo)
	KeyPath string // llave ssh local ("" = la dedicada o la de ssh por defecto)
	HubDir  string
	Default bool
	// Adopt: si la cuenta ya existe y no la creó copysse, usarla igual
	// (--adopt, con la confirmación de peligro adopt_user).
	Adopt bool
	// Team prepara el usuario de ese grupo (copysse-<grupo>) en lugar del
	// personal: cada miembro entra con su llave limitada al almacén del
	// grupo (docs/SERVIDOR.md §14). Ver servers_setup_team.go.
	Team string
	// Member es la etiqueta de la llave del miembro ("" = el usuario de
	// este equipo); MemberKey, la llave pública de OTRO miembro (entonces
	// este equipo no se registra); RemoveMember, el miembro que se quita.
	Member       string
	MemberKey    string
	RemoveMember string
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
	Team      string // grupo ("" = el usuario personal)
	Member    string // etiqueta de la llave que se añade o se quita
	Remove    bool   // se quita el miembro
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
	if req.Team != "" {
		return s.setupTeam(ctx, req, c)
	}
	return s.setupPersonal(ctx, req, c)
}

// setupPersonal prepara el usuario dedicado personal (copysse).
func (s *Servers) setupPersonal(ctx context.Context, req ServerSetupRequest, c Confirmer) (*ServerSetupResult, error) {
	if req.Member != "" || req.MemberKey != "" || req.RemoveMember != "" {
		return nil, usageError("--member, --member-key y --remove-member son de un grupo: van con --team")
	}
	admin, srv, err := setupTargets(req)
	if err != nil {
		return nil, userAccountError(err, req.Admin, userOf(req))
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
	preq := ProvisionRequest{User: userOf(req), HubDir: hubRel(srv.Hub()), Sudo: sudo, PublicKey: "ssh-ed25519 …", Adopt: req.Adopt}
	if key != nil {
		preq.PublicKey = key.Public
	}
	pv := &ServerSetupPreview{Admin: admin.Target, Target: srv.Target, User: preq.User, Key: key, CreateKey: key == nil,
		Sudo: sudo, Command: s.d.Provisioner.Describe(admin, preq)}
	if err := gateAsk(ctx, c, pv, setupConfirmations(pv, req.Adopt)...); err != nil {
		return nil, err
	}
	res, err := s.runSetup(ctx, admin, srv, preq, pv, true)
	return res, userAccountError(err, req.Admin, preq.User)
}

func setupConfirmations(pv *ServerSetupPreview, adopt bool) []domain.Confirmation {
	var out []domain.Confirmation
	if pv.CreateKey {
		out = append(out, domain.Confirmation{ID: ConfirmCreateKey,
			Text: "No hay llave ssh en este equipo. ¿Crear la llave dedicada ~/.ssh/copysse_ed25519?"})
	}
	out = append(out, domain.Confirmation{ID: ConfirmServerSetup, Danger: true, Text: fmt.Sprintf(
		"Se ejecutará como root en %s la orden de arriba: crea o repara el usuario %s. ¿Seguir?", pv.Admin, pv.User)})
	if adopt {
		out = append(out, domain.Confirmation{ID: ConfirmAdoptUser, Danger: true, Text: fmt.Sprintf(
			"--adopt: si la cuenta %s ya existe y no la creó copysse, pasará a ser suya: se marcará como de copysse, "+
				"se le dejará sin contraseña (\"*\") y recibirá la llave de este equipo y el almacén. Hazlo solo si es una "+
				"cuenta dedicada que no usa nadie más (una con contraseña o con sudo nunca se adopta). ¿Seguir?", pv.User)})
	}
	return out
}

// userAccountError explica qué hacer cuando la cuenta del servidor no vale.
func userAccountError(err error, admin, user string) error {
	switch {
	case errors.Is(err, ErrStillRoot):
		return fmt.Errorf("la cuenta %s %w. Quítale ese permiso en el servidor y repite «copysse server setup %s»: "+
			"el servidor no se ha registrado", user, err, admin)
	case errors.Is(err, ErrForeignUser):
		return fmt.Errorf("la cuenta %s %w: no la toco. Elige otro usuario o, si es una cuenta que preparaste solo para "+
			"copysse, adóptala desde la terminal con «copysse server setup %s --user %s --adopt --accept %s,%s»",
			user, err, admin, user, ConfirmServerSetup, ConfirmAdoptUser)
	case errors.Is(err, ErrUnsafeUser):
		return fmt.Errorf("la cuenta %s %w. Elige otro usuario: por defecto copysse crea uno propio, «%s»", user, err, DefaultServerUser)
	}
	return err
}

// runSetup crea la llave si hace falta, prepara el usuario como root y, con
// local (la llave es de este equipo), registra el servidor.
func (s *Servers) runSetup(ctx context.Context, admin, srv domain.Server, preq ProvisionRequest, pv *ServerSetupPreview,
	local bool) (*ServerSetupResult, error) {
	res := &ServerSetupResult{Preview: pv}
	key := pv.Key
	if key == nil && local {
		k, err := s.d.SSHKeys.CreateKey(ctx)
		if err != nil {
			return nil, fmt.Errorf("crear la llave ssh: %w", err)
		}
		key, res.KeyCreated = k, true
		preq.PublicKey = k.Public
	}
	if key != nil {
		res.Key = *key
	}
	if local {
		srv.Identity = key.Private
	}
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
	if facts.HasSudo {
		// setup.sh ya para antes; un usuario que puede hacerse root nunca se registra.
		return nil, fmt.Errorf("%w: %w", ErrUnsafeUser, ErrStillRoot)
	}
	res.Facts, res.Warnings = facts, setupWarnings(facts, preq.User)
	if !local {
		return res, nil
	}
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
	if f.Removed && f.Uncut {
		out = append(out, domain.Warning{Code: domain.WarnGeneric, Text: fmt.Sprintf("el servidor no tiene pkill: no se "+
			"cortaron las sesiones abiertas de %s, y quien acabas de quitar podría seguir dentro mientras mantenga una "+
			"conexión ssh abierta. Ciérralas en el servidor («sudo pkill -KILL -u %s»)", user, user)})
	}
	if f.Dropped > 0 {
		out = append(out, domain.Warning{Code: domain.WarnGeneric, Text: fmt.Sprintf("se quitaron %d líneas de "+
			"authorized_keys de %s que no pasaban por la puerta del grupo: solo pueden entrar los miembros", f.Dropped, user)})
	}
	return out
}

// setupTargets valida y deriva el administrador y el servidor dedicado.
func setupTargets(req ServerSetupRequest) (domain.Server, domain.Server, error) {
	if err := domain.ValidSSHTarget(req.Admin); err != nil {
		return domain.Server{}, domain.Server{}, usageError("%v", err)
	}
	user := userOf(req)
	if err := domain.ValidUnixUser(user); err != nil {
		return domain.Server{}, domain.Server{}, usageError("%v", err)
	}
	at := strings.LastIndex(req.Admin, "@")
	if at > 0 && req.Admin[:at] == user {
		return domain.Server{}, domain.Server{}, fmt.Errorf("%w: es el propio administrador", ErrUnsafeUser)
	}
	host := req.Admin[at+1:]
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

// hubRel es la carpeta del almacén relativa a la del usuario, limpia (sin
// "./" ni "//", que setup.sh rechaza).
func hubRel(hub string) string {
	return strings.TrimPrefix(strings.TrimPrefix(path.Clean(hub), "~/"), "/")
}
