package app

import (
	"context"
	"fmt"
)

// InstallCopysse es `server check --install-copysse`: si copysse falta en
// el servidor (o es más antiguo que este), sube este binario (CopysseUpload,
// con la confirmación install_copysse). Devuelve dónde quedó ("" si no
// hizo falta).
func (s *Servers) InstallCopysse(ctx context.Context, name string, c Confirmer) (string, error) {
	if s.d.Upload == nil {
		return "", fmt.Errorf("%w: a Servers le falta Upload", ErrMisconfig)
	}
	srv, err := resolveFor(ctx, s.d.Repo, name, "")
	if err != nil {
		return "", err
	}
	if srv.Bin != "" {
		return "", usageHint(fmt.Sprintf("%s usa el copysse de %s: actualízalo allí", srv.Name, srv.Bin), " (--bin)")
	}
	f, err := s.d.Prober.Probe(ctx, srv)
	if err != nil {
		return "", err
	}
	if f.CopyssePath != "" && sameOrNewer(f.Versions["copysse"], s.d.Upload.Version) {
		return "", nil
	}
	return s.d.Upload.Run(ctx, srv, f, c)
}
