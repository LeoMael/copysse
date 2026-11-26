package app

import (
	"context"
	"fmt"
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
	// Me, opcional, da la etiqueta por defecto de la llave de este equipo
	// en un grupo (server setup --team).
	Me    func() domain.Member
	Clock func() time.Time
}

// Servers registra servidores, conecta su espacio personal y los revisa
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
}

// ServerAddResult dice si el espacio personal se creó o ya existía.
type ServerAddResult struct {
	Server  domain.Server
	Space   string
	Created bool
}

// Add comprueba el servidor (una llamada ssh), crea el almacén y el espacio
// personal si no existen (frase nueva) o lo abre (frase existente), guarda
// la identidad en este equipo y registra el servidor.
func (s *Servers) Add(ctx context.Context, req ServerAddRequest) (*ServerAddResult, error) {
	srv := req.Server
	if err := srv.Validate(); err != nil {
		return nil, usageError("%v", err)
	}
	list, err := s.d.Repo.ListServers(ctx)
	if err != nil {
		return nil, err
	}
	for _, o := range list {
		if o.Name == srv.Name {
			return nil, usageError("ya hay un servidor %s; quítalo antes con «copysse server rm %s»", srv.Name, srv.Name)
		}
	}
	if err := s.requireBasics(ctx, srv); err != nil {
		return nil, err
	}
	if srv.Team != "" {
		return s.addTeam(ctx, srv)
	}
	created, identity, err := s.connectSpace(ctx, srv, domain.PersonalSpace)
	if err != nil {
		return nil, err
	}
	if err := s.d.Keys.SaveKey(ctx, srv.Name, domain.PersonalSpace, identity); err != nil {
		return nil, fmt.Errorf("guardar la llave del espacio: %w", err)
	}
	srv.Default = srv.Default || len(list) == 0
	if err := s.d.Repo.SaveServer(ctx, srv); err != nil {
		return nil, err
	}
	return &ServerAddResult{Server: srv, Space: domain.PersonalSpace, Created: created}, nil
}

// addTeam registra el usuario de un grupo (copysse-<grupo>@host): no tiene
// espacio personal; el del grupo se crea o se abre con team init o join.
func (s *Servers) addTeam(ctx context.Context, srv domain.Server) (*ServerAddResult, error) {
	srv.Default = false
	if err := s.d.Repo.SaveServer(ctx, srv); err != nil {
		return nil, err
	}
	return &ServerAddResult{Server: srv, Space: srv.Team}, nil
}

// requireBasics falla con CheckFailed si faltan las órdenes del almacén.
func (s *Servers) requireBasics(ctx context.Context, srv domain.Server) error {
	f, err := s.d.Prober.Probe(ctx, srv)
	if err != nil {
		return err
	}
	checks := serverChecks(f, srv)
	for _, c := range checks {
		if c.Level == CheckFail {
			return &CheckFailed{Checks: checks, First: c.Msg}
		}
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
	Server domain.Server
	Spaces []string // espacios con llave en este equipo
}

// List devuelve los servidores registrados (sin conectarse).
func (s *Servers) List(ctx context.Context) ([]ServerEntry, error) {
	list, err := s.d.Repo.ListServers(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]ServerEntry, 0, len(list))
	for _, srv := range list {
		spaces, err := s.d.Keys.KnownSpaces(ctx, srv.Name)
		if err != nil {
			return nil, err
		}
		out = append(out, ServerEntry{Server: srv, Spaces: spaces})
	}
	return out, nil
}

// Resolve elige el servidor: el nombrado o, sin nombre, el único o el de
// por defecto.
func (s *Servers) Resolve(ctx context.Context, name string) (domain.Server, error) {
	return resolveServer(ctx, s.d.Repo, name)
}
