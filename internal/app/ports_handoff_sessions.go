package app

import (
	"context"
	"errors"
	"fmt"
	"time"

	"copysse/internal/domain"
)

// Puertos de las sesiones del servidor (docs/DISENO_v0.4.0.md §5).

var (
	// ErrRemoteOld: el copysse del servidor no sabe hacer lo que se le pide.
	ErrRemoteOld = fmt.Errorf("%w: el copysse del servidor es antiguo para esto", ErrEnvIncomplete)
	// ErrHandoffUnreadable: el estado de un traspaso no se puede leer, así que
	// no se sabe qué es suyo.
	ErrHandoffUnreadable = fmt.Errorf("%w: el estado de un traspaso no se puede leer", ErrIntegrity)
	// ErrProcessChanged: el proceso ya no es el que se vio.
	ErrProcessChanged = errors.New("ese proceso ya no es el que se vio")
)

// UnreadableFix es qué hacer con el estado de un traspaso que no se puede leer
// (el mensaje ya dice qué archivo es).
const UnreadableFix = "si lo hizo una versión más nueva, actualiza copysse; si ya no lo usas, borra ese archivo (y el .token de al lado, si está): " +
	"ni la conversación ni la carpeta de trabajo se tocan"

// RemoteSessions pregunta al copysse del servidor por lo que hay abierto allí
// y lo para o lo borra (infra/handoff.Link), con los argumentos validados y
// citados. Lo que responde no es de fiar: llega validado, saneado y con topes.
// ErrRemoteOld si el de allí no lo sabe hacer.
type RemoteSessions interface {
	// There son los traspasos que hay allí, de cualquier equipo, y los agentes
	// abiertos.
	There(ctx context.Context, s domain.Server, bin string) (*domain.RemoteThere, error)
	// Sessions son las conversaciones de todas las cuentas de allí: las
	// abiertas o, con all, todas.
	Sessions(ctx context.Context, s domain.Server, bin string, all bool) (*domain.RemoteOpen, error)
	// StopProc pide a p que termine (SIGTERM) y espera; solo si allí sigue
	// siendo el mismo proceso (ErrProcessChanged si no).
	StopProc(ctx context.Context, s domain.Server, bin string, p domain.RemoteProc) error
	// RemoveSession manda la conversación a la papelera de allí.
	RemoveSession(ctx context.Context, s domain.Server, bin string, c domain.RemoteSession) error
}

// AgentProver es opcional, con AgentTracker. AgentTracker acepta ante la duda
// (es para no borrar lo que esté abierto); GenuineAgent solo si el ejecutable
// de verdad concuerda: es lo que se exige para decir que se puede parar.
type AgentProver interface {
	GenuineAgent(p domain.Process) bool
}

// genuineAgent es GenuineAgent o, si t no lo tiene, AgentProcess.
func genuineAgent(t Tool, tr AgentTracker) func(domain.Process) bool {
	if pr, ok := As[AgentProver](t); ok {
		return pr.GenuineAgent
	}
	return tr.AgentProcess
}

// ProcessHolder coge un proceso por su pid: mientras se tiene, el sistema no
// puede dar ese pid a otro (donde lo permite: pidfd en Linux).
type ProcessHolder interface {
	Hold(pid int) (HeldProcess, error)
}

// HeldProcess es un proceso cogido.
type HeldProcess interface {
	// Terminate le pide que termine (SIGTERM). Nunca lo mata.
	Terminate() error
	Alive() bool
	Release()
}

// Esperas tras pedir a un proceso que termine.
const (
	stopWait = 15 * time.Second
	stopStep = 200 * time.Millisecond
)
