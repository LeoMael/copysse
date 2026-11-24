package app

import (
	"context"
	"errors"
	"fmt"
	"runtime"

	"copysse/internal/domain"
)

// BundleInspection es lo que dice un paquete antes de importarlo: su
// manifiesto (ya verificado contra los sha256), la versión local de la
// herramienta y los avisos que app sabe dar sin planificar.
type BundleInspection struct {
	Manifest Manifest
	// Kind es BundleKindConversations o BundleKindExtensions.
	Kind         string
	Known        bool   // la herramienta del paquete está registrada aquí
	LocalVersion string // Tool.Detect (solo si Known)
	LocalFound   bool
	Warnings     []domain.Warning
}

// Inspect extrae y verifica el paquete en una carpeta temporal, lee su
// manifiesto y borra la carpeta. No resuelve cuentas, no planifica ni
// instala nada: sirve para enseñar qué trae el paquete antes de importarlo.
func (s *Sessions) Inspect(ctx context.Context, path string) (res *BundleInspection, err error) {
	b, err := s.d.Bundles.Extract(ctx, path)
	if err != nil {
		return nil, fmt.Errorf("abrir el paquete %s: %w", path, err)
	}
	defer func() {
		if cerr := b.Close(); cerr != nil {
			err = errors.Join(err, fmt.Errorf("borrar la carpeta temporal del paquete: %w", cerr))
		}
	}()
	m := b.Manifest()
	if !m.Tool.Valid() {
		return nil, fmt.Errorf("el paquete es de una herramienta desconocida (%q)", m.Tool)
	}
	res = &BundleInspection{Manifest: m, Kind: bundleKind(m)}
	if t, ok := s.d.Tools.Get(m.Tool); ok {
		res.Known = true
		res.LocalVersion, res.LocalFound = t.Detect(ctx)
	} else {
		res.Warnings = append(res.Warnings, domain.Warning{Code: domain.WarnToolMissing,
			Text: fmt.Sprintf("copysse no sabe importar paquetes de %s en esta versión", m.Tool)})
	}
	if w, ok := crossOSWarning(m.Source.OS, runtime.GOOS); ok {
		res.Warnings = append(res.Warnings, w)
	}
	return res, nil
}

// bundleKind es el tipo del paquete (los antiguos, sin campo, son de
// conversaciones).
func bundleKind(m Manifest) string {
	if m.IsExtensions() {
		return BundleKindExtensions
	}
	return BundleKindConversations
}
