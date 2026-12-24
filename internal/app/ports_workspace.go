package app

import (
	"context"
	"io"
	"time"

	"copysse/internal/domain"
)

// WorkspaceAdmin lista, crea y borra workspaces del servidor personal
// (infra/hub: wsls, wsnew y wsrm).
type WorkspaceAdmin interface {
	// Workspaces son los del servidor, sin abrirlos, y lo suelto (nil si no hay).
	Workspaces(ctx context.Context, s domain.Server) ([]domain.WorkspaceInfo, *domain.LooseInfo, error)
	// NewWorkspace lo crea; con w.Encrypted, con su destinatario y su llave
	// envuelta. ErrHubExists si ya existe.
	NewWorkspace(ctx context.Context, s domain.Server, w domain.WorkspaceInfo, recipient string, wrappedKey []byte) error
	// RemoveWorkspace lo borra entero (con «personal», también sus skills).
	// ErrHubMissing si no existe.
	RemoveWorkspace(ctx context.Context, s domain.Server, name string) error
}

// HubPairs deja la llave envuelta de un workspace esperando a otro equipo
// (infra/hub). Solo hay una por workspace, dura poco y se toma una vez.
type HubPairs interface {
	PutPair(ctx context.Context, s domain.Server, space string, wrapped []byte, ttl time.Duration) (time.Time, error)
	// TakePair la aparta (ErrPairGone si no hay); ReturnPair lo deshace.
	TakePair(ctx context.Context, s domain.Server, space string) (name string, wrapped []byte, err error)
	ReturnPair(ctx context.Context, s domain.Server, space, name string) error
}

// CodeMaker genera los códigos que hacen de frase (infra/secret).
type CodeMaker interface {
	PairCode() (string, error)
	RecoveryCode() (string, error)
}

// WorkspaceMemory guarda lo que este equipo recuerda de los workspaces de un
// servidor, y olvida uno (infra/hubstate).
type WorkspaceMemory interface {
	LoadMemo(ctx context.Context, server string) (domain.WorkspaceMemo, error)
	// UpdateMemo lo vuelve a leer, lo cambia y lo guarda con un candado.
	UpdateMemo(ctx context.Context, server string, change func(*domain.WorkspaceMemo)) error
	// ForgetSpace borra de este equipo la llave y el estado de un espacio, y
	// dice si había llave.
	ForgetSpace(ctx context.Context, server, space string) (bool, error)
}

// PassFiles cifra archivos solo con una frase (age con scrypt; infra/secret).
type PassFiles interface {
	SealWithPass(src io.Reader, dst io.Writer, pass string) error
	OpenWithPass(src io.Reader, dst io.Writer, pass string) error // ErrWrongPassphrase
}
