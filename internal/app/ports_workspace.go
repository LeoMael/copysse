package app

import (
	"context"
	"io"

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
