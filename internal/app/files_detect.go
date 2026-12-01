package app

import (
	"context"
	"fmt"

	"copysse/internal/domain"
)

// FileKind es lo que contiene un archivo según su contenido (no su extensión).
type FileKind string

// Clases de archivo que reconoce DetectFile.
const (
	FileConversations FileKind = "conversations" // paquete .copysse (gzip+tar con manifiesto de copysse)
	FileExtensions    FileKind = "extensions"    // paquete .copysse de extensiones (skills, commands, agents o reglas)
	FileAccount       FileKind = "account"       // inicio de sesión cifrado con age (.copysse-auth)
	FileUnknown       FileKind = "unknown"       // cualquier otra cosa
)

// FileProbe mira el contenido de un archivo para decir qué es, sin extraer
// ni descifrar nada (lo implementa infra/filekind).
type FileProbe interface {
	Probe(ctx context.Context, path string) (FileProbeResult, error)
}

// FileProbeResult es lo que vio el FileProbe. Manifest es el manifiesto de
// un paquete de conversaciones, leído pero NO verificado (Inspect lo
// verifica); Reason explica en español por qué un archivo es FileUnknown.
type FileProbeResult struct {
	Kind     FileKind
	Manifest *Manifest
	Reason   string
}

// FileDetection es el resultado de DetectFile.
type FileDetection struct {
	Path     string
	Kind     FileKind
	Manifest *Manifest // solo FileConversations y FileExtensions (sin verificar)
	Known    bool      // la herramienta del paquete está registrada aquí
	Reason   string    // solo FileUnknown
	Warnings []domain.Warning
}

// FileDetector dice qué contiene un archivo para abrir el asistente que
// toca. Se construye con NewFileDetector.
type FileDetector struct {
	tools ToolSource
	probe FileProbe
}

// NewFileDetector valida las dependencias y construye el servicio.
func NewFileDetector(tools ToolSource, probe FileProbe) (*FileDetector, error) {
	if err := requireDeps("FileDetector", has("Tools", tools != nil), has("Probe", probe != nil)); err != nil {
		return nil, err
	}
	return &FileDetector{tools: tools, probe: probe}, nil
}

// DetectFile mira el contenido de path: un paquete de conversaciones, un
// archivo de cuenta o algo que no es de copysse. Solo falla si no se puede
// leer el archivo.
func (d *FileDetector) DetectFile(ctx context.Context, path string) (*FileDetection, error) {
	r, err := d.probe.Probe(ctx, path)
	if err != nil {
		return nil, fmt.Errorf("leer %s: %w", path, err)
	}
	out := &FileDetection{Path: path, Kind: r.Kind, Manifest: r.Manifest, Reason: r.Reason}
	switch {
	case (r.Kind == FileConversations || r.Kind == FileExtensions) && r.Manifest == nil:
		out.Kind, out.Reason = FileUnknown, "el paquete no trae manifiesto"
	case r.Kind == FileConversations || r.Kind == FileExtensions:
		_, out.Known = d.tools.Get(r.Manifest.Tool)
		if !out.Known {
			out.Warnings = append(out.Warnings, domain.Warning{Code: domain.WarnToolMissing,
				Text: fmt.Sprintf("copysse no sabe importar paquetes de %s en esta versión", r.Manifest.Tool)})
		}
	case r.Kind != FileAccount:
		out.Kind = FileUnknown
	}
	return out, nil
}
