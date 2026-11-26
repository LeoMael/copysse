package app

import (
	"context"
	"errors"
	"fmt"
	"time"

	"copysse/internal/domain"
)

// ErrChatOpen: la conversación está abierta en este equipo; solo se pasa
// en un punto de corte (docs/SERVIDOR.md §5.1).
var ErrChatOpen = errors.New("la conversación está abierta")

// HandoffDeps son las dependencias de Handoff (este equipo); todas
// obligatorias salvo Self y Clock.
type HandoffDeps struct {
	Hub       *Hub // conversaciones, paquetes, cuentas, Installer y servidores
	Prober    HubProber
	Link      HandoffLink
	Snapshots ProjectSnapshots
	Records   HandoffRecords
	Runtimes  RuntimeProber
	// Version es la de este copysse (la del servidor tiene que ser al
	// menos de la misma versión menor).
	Version string
	// Self es este binario (para --install-copysse); nil = no se ofrece.
	Self func() (string, error)
	// GOOS y GOARCH son los de este binario (runtime).
	GOOS, GOARCH string
	// Rand son 4 cifras hexadecimales para el id.
	Rand  func() string
	Clock func() time.Time
}

// Handoff pasa el trabajo al servidor y lo trae de vuelta (§5). Se
// construye con NewHandoff.
type Handoff struct{ d HandoffDeps }

// NewHandoff valida las dependencias.
func NewHandoff(d HandoffDeps) (*Handoff, error) {
	err := requireDeps("Handoff", has("Hub", d.Hub != nil), has("Prober", d.Prober != nil), has("Link", d.Link != nil),
		has("Snapshots", d.Snapshots != nil), has("Records", d.Records != nil), has("Runtimes", d.Runtimes != nil),
		has("Rand", d.Rand != nil))
	if err != nil {
		return nil, err
	}
	return &Handoff{d: d}, nil
}

func (h *Handoff) now() time.Time { return clockNow(h.d.Clock).UTC().Truncate(time.Second) }

// server es el servidor personal nombrado (o el único o el de por
// defecto): un traspaso nunca va al usuario de un grupo, cuya puerta solo
// deja usar el almacén.
func (h *Handoff) server(ctx context.Context, name string) (domain.Server, error) {
	return resolveFor(ctx, h.d.Hub.d.Servers, name, "")
}

// remoteBin es el copysse del servidor: el de la configuración, el que vio
// la sonda o, si no, el del PATH.
func remoteBin(s domain.Server, f *ServerFacts) string {
	switch {
	case s.Bin != "":
		return s.Bin
	case f != nil && f.CopyssePath != "":
		return f.CopyssePath
	}
	return "copysse"
}

// AttachArgv es la orden para engancharse a la sesión del agente (§5.5).
func AttachArgv(s domain.Server, tmux string) []string {
	out := []string{"ssh", "-t"}
	if s.Identity != "" {
		out = append(out, "-i", s.Identity)
	}
	return append(out, "--", s.Target, "tmux", "-L", domain.TmuxSocket, "attach", "-t", tmux)
}

// handoffTool comprueba que la herramienta puede pasar el trabajo: la de
// las conversaciones del servidor y que sabe reanudar. agy no (§3).
func (h *Handoff) handoffTool(t Tool) error {
	if !hubTool(t) {
		return h.d.Hub.hubUnsupported(t)
	}
	if name, exp := Describe(t); exp {
		return usageError("%s es experimental: no se puede pasar su trabajo al servidor", name)
	}
	if _, ok := As[Resumer](t); !ok {
		return usageError("%s no sabe reanudar una conversación: no se puede pasar su trabajo", t.ID())
	}
	return nil
}

// findRecord elige el traspaso: por id o, si no, el único del servidor y
// del proyecto (root "" = cualquiera).
func (h *Handoff) findRecord(ctx context.Context, server, id, root string) (*domain.HandoffRecord, error) {
	list, err := h.d.Records.List(ctx)
	if err != nil {
		return nil, err
	}
	var found []domain.HandoffRecord
	for _, r := range list {
		if (id != "" && r.ID == id) || (id == "" && (server == "" || r.Server == server) && (root == "" || r.Root == root)) {
			found = append(found, r)
		}
	}
	switch len(found) {
	case 0:
		return nil, usageError("no hay ningún traspaso en marcha%s (míralos con «copysse handoff status --all»)", forWhat(id))
	case 1:
		return &found[0], nil
	}
	return nil, usageError("hay %d traspasos en marcha: elige uno con --id (míralos con «copysse handoff status --all»)",
		len(found))
}

func forWhat(id string) string {
	if id != "" {
		return " con el id " + id
	}
	return " de este proyecto"
}

// projectRoot es la raíz del proyecto de dir: la del worktree de git o la
// propia carpeta.
func (h *Handoff) projectRoot(ctx context.Context, dir string) (domain.Project, string, error) {
	p, err := h.d.Hub.d.Projects.Project(ctx, projectDir(dir))
	if err != nil {
		return domain.Project{}, "", fmt.Errorf("la carpeta del proyecto: %w", err)
	}
	if p.Git != nil && p.Git.TopLevel != "" {
		return p, p.Git.TopLevel, nil
	}
	return p, p.Root, nil
}
