package app

import (
	"context"
	"fmt"
	"strings"
	"time"

	"copysse/internal/domain"
)

// ServersDeps son las dependencias de Servers; todas obligatorias salvo
// Provisioner, SSHKeys y Clock (nil = la hora del sistema).
type ServersDeps struct {
	Repo        ServerRepo
	Admin       HubAdmin
	Prober      HubProber
	Keys        SpaceKeys
	Cipher      SpaceCipher
	Pass        PassCipher
	Passphrases Passphrases
	// Provisioner y SSHKeys, opcionales, permiten `server setup`.
	Provisioner ServerProvisioner
	SSHKeys     LocalSSHKeys
	// TeamKeys, opcional, lista las llaves de un grupo (server setup --team
	// --list-members).
	TeamKeys TeamKeyLister
	// Members, opcional, quita del índice de un grupo a quien se le quitó
	// la llave (server setup --team --remove-member).
	Members MemberForgetter
	// Me, opcional, da la etiqueta por defecto de la llave de este equipo
	// en un grupo (server setup --team).
	Me func() domain.Member
	// Upload, opcional, sube este copysse al servidor (server check
	// --install-copysse).
	Upload *CopysseUpload
	// Lo de conectar (docs/API_v0.5.0.md §1), todo opcional: la contraseña,
	// el estado de la conexión, los alias y las llaves de ~/.ssh, y añadir
	// una llave al servidor.
	Passwords  SSHPasswords
	Conns      SSHConnections
	Hosts      SSHConfigHosts
	KeyList    SSHKeyLister
	KeyInstall KeyInstaller
	// TerminalSSH: ssh tiene una terminal en la que preguntar él mismo.
	TerminalSSH bool
	// Version es la de este copysse ("" = no se sabe).
	Version string
	Clock   func() time.Time
}

// Servers registra servidores, conecta con ellos y los revisa
// (docs/SERVIDOR.md §6). Se construye con NewServers.
type Servers struct{ d ServersDeps }

// NewServers valida las dependencias.
func NewServers(d ServersDeps) (*Servers, error) {
	err := requireDeps("Servers", has("Repo", d.Repo != nil), has("Admin", d.Admin != nil),
		has("Prober", d.Prober != nil), has("Keys", d.Keys != nil), has("Cipher", d.Cipher != nil),
		has("Pass", d.Pass != nil), has("Passphrases", d.Passphrases != nil))
	if err != nil {
		return nil, err
	}
	return &Servers{d: d}, nil
}

// ServerAddRequest es `server add`.
type ServerAddRequest struct {
	Server domain.Server
	ConnectOptions
	// OpenPersonal, además, crea o abre «personal» con su frase, como hacía
	// la v0.4 (server add --passphrase-stdin; lo usan SSHorus y los scripts).
	OpenPersonal bool
}

// ServerAddResult es el servidor registrado y cómo se entró.
type ServerAddResult struct {
	Server   domain.Server
	Auth     string // AuthByKey, AuthByPassword o AuthBySSH
	Conn     domain.ConnState
	LastUsed bool
	Space    string // el espacio que se abrió ("" si ninguno) o el grupo
	Created  bool   // ese espacio no existía
}

// Add comprueba que se entra en el servidor y que tiene lo básico, y lo
// registra como el último usado. No crea nada en él (salvo OpenPersonal).
func (s *Servers) Add(ctx context.Context, req ServerAddRequest, c Confirmer) (*ServerAddResult, error) {
	srv := req.Server
	if err := s.checkNew(ctx, req); err != nil {
		return nil, err
	}
	var f *ServerFacts
	err := s.dial(ctx, srv, req.ConnectOptions, c, func(ctx context.Context) (err error) {
		f, err = s.requireBasics(ctx, srv)
		return err
	})
	if err != nil {
		return nil, err
	}
	if srv.Team != "" {
		return s.addTeam(ctx, srv, f)
	}
	res := &ServerAddResult{Server: srv, Auth: authOf(req), LastUsed: true}
	if req.OpenPersonal {
		if err := s.openPersonal(ctx, srv, res); err != nil {
			return nil, err
		}
	}
	if err := s.d.Repo.SaveServer(ctx, srv); err != nil {
		return nil, err
	}
	res.Conn = s.state(ctx, srv)
	return res, s.remember(ctx, srv)
}

// checkNew valida un servidor que se va a registrar, sin conectar.
func (s *Servers) checkNew(ctx context.Context, req ServerAddRequest) error {
	srv := req.Server
	if err := srv.Validate(); err != nil {
		return usageError("%v", err)
	}
	if req.OpenPersonal && req.Password {
		return flagsError("--password-stdin y --passphrase-stdin no van juntos", "conecta primero y abre después tu workspace")
	}
	list, err := s.d.Repo.ListServers(ctx)
	if err != nil {
		return err
	}
	for _, o := range list {
		if o.Name == srv.Name {
			return usageHint("ya hay un servidor "+srv.Name, "; conéctate con «copysse server use "+srv.Name+"» o quítalo antes "+
				"con «copysse server forget "+srv.Name+"»", StepServers)
		}
	}
	return checkTeamTarget(srv)
}

func authOf(req ServerAddRequest) string {
	switch {
	case req.Password:
		return AuthByPassword
	case req.Server.Identity != "":
		return AuthByKey
	}
	return AuthBySSH
}

// openPersonal crea o abre el espacio personal y guarda su llave aquí.
func (s *Servers) openPersonal(ctx context.Context, srv domain.Server, res *ServerAddResult) error {
	created, identity, err := s.connectSpace(ctx, srv, domain.PersonalSpace)
	if err != nil {
		return err
	}
	if err := s.d.Keys.SaveKey(ctx, srv.Name, domain.PersonalSpace, identity); err != nil {
		return fmt.Errorf("guardar la llave del espacio: %w", err)
	}
	res.Space, res.Created = domain.PersonalSpace, created
	return nil
}

// addTeam registra el usuario de un grupo (copysse-<grupo>@host): no tiene
// espacio personal; el del grupo se crea o se abre con team init o join.
// Tiene que entrar por la puerta de un grupo (la sonda dice gate=1: I2).
func (s *Servers) addTeam(ctx context.Context, srv domain.Server, f *ServerFacts) (*ServerAddResult, error) {
	if !f.Gate {
		base := srv.Target + " no entra por la puerta de un grupo: no es el usuario de un grupo preparado"
		return nil, WithSteps(&CheckFailed{Checks: s.checks(f, srv), First: fmt.Sprintf("%s con «copysse server setup "+
			"ADMIN@HOST --team %s»", base, srv.Team)}, fmt.Sprintf("%v: %s", ErrEnvIncomplete, base), StepTeams)
	}
	srv.Default = false
	if err := s.d.Repo.SaveServer(ctx, srv); err != nil {
		return nil, err
	}
	return &ServerAddResult{Server: srv, Auth: AuthBySSH, Conn: s.state(ctx, srv), Space: srv.Team}, nil
}

// requireBasics falla con CheckFailed si faltan las órdenes del almacén;
// si no, devuelve lo que se vio.
func (s *Servers) requireBasics(ctx context.Context, srv domain.Server) (*ServerFacts, error) {
	f, err := s.d.Prober.Probe(ctx, srv)
	if err != nil {
		return nil, err
	}
	checks := s.checks(f, srv)
	for _, c := range checks {
		if c.Level == CheckFail {
			return nil, &CheckFailed{Checks: checks, First: c.Msg}
		}
	}
	return f, nil
}

// errTeamDefault: el servidor de un grupo nunca es el de por defecto (ese
// es el de tu espacio personal): se elige con --team.
var errTeamDefault = flagsError("--default no va con --team: el servidor de un grupo se elige siempre con "+
	"--team EQUIPO, y el de por defecto es el de tu espacio personal",
	"el servidor de un grupo no puede ser el de por defecto, que es el de tu espacio personal")

// checkTeamTarget exige que el servidor de un grupo sea su usuario,
// copysse-<grupo>@… (I2): registrar otro usuario como grupo no debe depender
// de que allí falte una orden «hub». Tampoco puede ser el de por defecto.
func checkTeamTarget(srv domain.Server) error {
	if srv.Team == "" {
		return nil
	}
	if srv.Default {
		return errTeamDefault
	}
	user, _, ok := strings.Cut(srv.Target, "@")
	if !ok || user != domain.TeamUser(srv.Team) {
		return usageError("el servidor del grupo %s es %s@EQUIPO, no %s", srv.Team, domain.TeamUser(srv.Team), srv.Target)
	}
	return nil
}

// connectSpace abre el espacio personal si existe o lo crea si no.
func (s *Servers) connectSpace(ctx context.Context, srv domain.Server, space string) (bool, string, error) {
	return s.spaces().connect(ctx, srv, space, domain.SpacePersonal)
}

func (s *Servers) spaces() spaceOpener {
	return spaceOpener{admin: s.d.Admin, cipher: s.d.Cipher, pass: s.d.Pass, phrases: s.d.Passphrases, clock: s.d.Clock}
}

// ServerEntry es una fila de `server ls`.
type ServerEntry struct {
	Server   domain.Server
	Spaces   []string // espacios con llave en este equipo
	LastUsed bool
	Conn     domain.ConnState
	Resolved *domain.SSHHost // a dónde lleva según ssh (nil si no se sabe)
}

// List devuelve los servidores registrados (sin conectarse).
func (s *Servers) List(ctx context.Context) ([]ServerEntry, error) {
	list, err := s.d.Repo.ListServers(ctx)
	if err != nil {
		return nil, err
	}
	last := lastUsed(ctx, s.d.Repo)
	out := make([]ServerEntry, 0, len(list))
	for _, srv := range list {
		spaces, err := s.d.Keys.KnownSpaces(ctx, srv.Name)
		if err != nil {
			return nil, err
		}
		e := ServerEntry{Server: srv, Spaces: spaces, LastUsed: srv.Name == last, Conn: s.state(ctx, srv)}
		if s.d.Hosts != nil {
			if h, ok := s.d.Hosts.ResolveTarget(ctx, srv); ok {
				e.Resolved = &h
			}
		}
		out = append(out, e)
	}
	return out, nil
}

// Resolve elige el servidor: el nombrado o, sin nombre, el fijado, el último
// usado o el único.
func (s *Servers) Resolve(ctx context.Context, name string) (domain.Server, error) {
	return resolveServer(ctx, s.d.Repo, name)
}
