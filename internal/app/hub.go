package app

import (
	"context"
	"fmt"
	"time"

	"copysse/internal/domain"
)

// HubDeps son las dependencias de Hub; todas obligatorias salvo Clock (nil =
// la hora del sistema).
type HubDeps struct {
	Servers  ServerRepo
	Reader   HubReader
	Writer   HubWriter
	Creds    HubCreds
	Keys     SpaceKeys
	State    HubState
	Cipher   SpaceCipher
	Pass     PassCipher
	Objects  ObjectFiles
	Logs     LogStatter
	Phrases  Passphrases
	Tools    ToolSource
	Accounts AccountLookup
	Sessions *Sessions
	Auth     *Auth
	FS       Installer
	Projects ProjectProber
	Scratch  ScratchDir
	// Secrets busca posibles secretos en lo que va a un grupo (§4.3).
	Secrets SecretScanner
	// Me es quien sube (nombre y equipo declarados).
	Me func() domain.Member
	// Device, opcional, es la identidad de este equipo, con los nombres que
	// tuvo antes (para reconocer lo suyo).
	Device func() domain.Device
	// NewID da un UUID v4 nuevo (ramas e ids de entrega).
	NewID func() string
	Clock func() time.Time
	// Memo y Spaces, opcionales, son los workspaces: lo que este equipo
	// recuerda de ellos y lo que dice el servidor (nil = solo «personal»).
	Memo   WorkspaceMemory
	Spaces WorkspaceAdmin
}

// Hub sube y baja conversaciones y entregas de cuenta a un espacio del
// servidor (docs/SERVIDOR.md §2 y §13). Se construye con NewHub.
type Hub struct{ d HubDeps }

// NewHub valida las dependencias.
func NewHub(d HubDeps) (*Hub, error) {
	err := requireDeps("Hub", has("Servers", d.Servers != nil), has("Reader", d.Reader != nil),
		has("Writer", d.Writer != nil), has("Creds", d.Creds != nil), has("Keys", d.Keys != nil),
		has("State", d.State != nil), has("Cipher", d.Cipher != nil), has("Pass", d.Pass != nil),
		has("Objects", d.Objects != nil), has("Logs", d.Logs != nil), has("Phrases", d.Phrases != nil),
		has("Tools", d.Tools != nil), has("Accounts", d.Accounts != nil), has("Sessions", d.Sessions != nil),
		has("Auth", d.Auth != nil), has("FS", d.FS != nil), has("Projects", d.Projects != nil),
		has("Scratch", d.Scratch != nil), has("Secrets", d.Secrets != nil), has("Me", d.Me != nil),
		has("NewID", d.NewID != nil))
	if err != nil {
		return nil, err
	}
	return &Hub{d: d}, nil
}

// HubTarget elige servidor ("" = el fijado, el último usado o el único) y
// espacio.
type HubTarget struct {
	Server string
	// Space es un grupo; "" o «personal», el servidor propio.
	Space string
	// Workspace, en el servidor propio, es cuál ("" = el último usado).
	Workspace string
}

// view es un espacio leído: HEAD, el índice ya verificado y descifrado,
// la identidad local y lo que este equipo había visto.
type view struct {
	srv       domain.Server
	space     string
	identity  string
	recipient string
	head      domain.HubHead
	index     *domain.HubIndex
	state     domain.SyncState
	loaded    domain.SyncState // state tal como se leyó o se guardó la última vez
	team      bool             // espacio de un grupo
	plain     bool             // workspace sin cifrar: sin llave (hub_plain.go)
	plainOK   bool             // y aquí ya se aceptó subir a él
}

func (h *Hub) now() time.Time { return clockNow(h.d.Clock).UTC().Truncate(time.Second) }

// open resuelve el servidor, carga la llave y lee el espacio. Un índice con
// una revisión menor que la más alta vista aquí es un error de integridad.
func (h *Hub) open(ctx context.Context, tg HubTarget) (*view, error) {
	v, err := h.locateSpace(ctx, tg)
	if err != nil {
		return nil, err
	}
	if err := h.unlock(ctx, v, v.space); err != nil {
		return nil, err
	}
	if err := h.loadState(ctx, v); err != nil {
		return nil, err
	}
	if err := h.reload(ctx, v); err != nil {
		return v, h.whyUnreadable(ctx, v, v.space, err)
	}
	return v, h.seen(ctx, v)
}

// locateSpace elige el servidor y el espacio de tg, sin conectar.
func (h *Hub) locateSpace(ctx context.Context, tg HubTarget) (*view, error) {
	team := teamOf(tg)
	if team != "" {
		if err := domain.ValidTeamName(team); err != nil {
			return nil, usageError("%v", err)
		}
		if tg.Workspace != "" {
			return nil, flagsError("--space y --team no van juntos: un grupo tiene su propio espacio",
				"un grupo tiene su propio espacio: no se elige workspace")
		}
	}
	srv, err := resolveFor(ctx, h.d.Servers, tg.Server, team)
	if err != nil {
		return nil, err
	}
	v := &view{srv: srv, space: team, team: team != ""}
	if !v.team {
		v.space, err = h.workspaceOf(ctx, srv, tg)
	}
	return v, err
}

// seen anota la revisión que se acaba de ver si es nueva, también cuando lo
// que se iba a hacer falle después: así se nota si el servidor retrocede.
func (h *Hub) seen(ctx context.Context, v *view) error {
	if v.head.Rev <= v.state.MaxRev {
		return nil
	}
	return h.saveState(ctx, v)
}

// reload vuelve a leer HEAD y el índice (tras un ErrHubStale).
func (h *Hub) reload(ctx context.Context, v *view) error {
	head, enc, err := h.d.Reader.Head(ctx, v.srv, v.space)
	if err != nil {
		return err
	}
	if head.Rev < v.state.MaxRev {
		return integrityError("el servidor devolvió el índice %d y este equipo ya vio el %d: "+
			"alguien pudo haber vuelto atrás el almacén", head.Rev, v.state.MaxRev)
	}
	idx := newIndex(v.space)
	if head.Rev > 0 {
		if idx, err = h.decode(v, enc); err != nil {
			if v.team {
				base := fmt.Sprintf("%v; pudo romperlo otro miembro del grupo", err)
				return WithSteps(fmt.Errorf("%w; si lo rompió otro miembro del grupo, se repara con «copysse team repair %s»",
					err, v.space), base, StepTeams)
			}
			return err
		}
		if idx.Rev != head.Rev || idx.Space != v.space {
			return integrityError("el índice dice ser la revisión %d de %q y HEAD apunta a la %d de %q",
				idx.Rev, idx.Space, head.Rev, v.space)
		}
	}
	v.head, v.index = head, idx
	dropStaleBases(v)
	dropStaleExts(v) // un workspace lleva las dos cosas en su índice
	return nil
}

// member es quien sube: el usuario y el equipo de aquí; en un grupo, con el
// nombre con el que este equipo se unió (--name).
func (h *Hub) member(v *view) domain.Member {
	me := h.d.Me()
	if v.team && v.state.Team != nil && v.state.Team.Member.Name != "" {
		me.Name = v.state.Team.Member.Name
	}
	return me
}

// saveState recuerda la revisión más alta vista y las bases de los chats.
func (h *Hub) saveState(ctx context.Context, v *view) error {
	if v.head.Rev > v.state.MaxRev {
		v.state.MaxRev = v.head.Rev
	}
	err := h.d.State.Update(context.WithoutCancel(ctx), v.srv.Name, v.space, func(now *domain.SyncState) {
		*now = domain.MergeSync(v.loaded, v.state, *now)
	})
	if err != nil {
		return fmt.Errorf("guardar el estado del espacio: %w", err)
	}
	v.loaded = v.state.Clone()
	return nil
}

// loadState lee lo que este equipo vio del espacio.
func (h *Hub) loadState(ctx context.Context, v *view) (err error) {
	if v.state, err = h.d.State.Load(ctx, v.srv.Name, v.space); err == nil {
		v.loaded = v.state.Clone()
	}
	return err
}

// scratch crea una carpeta temporal privada y devuelve cómo borrarla.
func (h *Hub) scratch() (string, func(*error), error) {
	dir, done, err := h.d.Scratch()
	if err != nil {
		return "", nil, fmt.Errorf("crear la carpeta temporal: %w", err)
	}
	return dir, func(e *error) {
		if cerr := done(); cerr != nil && *e == nil {
			*e = fmt.Errorf("borrar la carpeta temporal: %w", cerr)
		}
	}, nil
}
