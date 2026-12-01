package app

import (
	"context"
	"errors"
	"fmt"
	"runtime"
	"strconv"

	"copysse/internal/domain"
	"copysse/internal/infra/text"
)

// ExtInspectRequest pide ver un paquete de extensiones sin instalar nada.
type ExtInspectRequest struct {
	Path string
	// Ref es la que se ve entera: «tipo:nombre» o su número en el paquete (""
	// = ninguna, salvo que solo traiga una).
	Ref string
	// File es el archivo a leer de ella ("" = el principal).
	File string
}

// ExtBundleItem es una extensión de un paquete.
type ExtBundleItem struct {
	// Index es su número en el paquete, desde 1.
	Index int
	Ext   domain.Extension
	Files int
	// Code es qué ejecuta: lo que se enseñará al importarla.
	Code []string
	// SecretNames son las variables con secreto (solo nombres).
	SecretNames []string
}

// ExtBundle es lo que trae un paquete de extensiones. Nada es de fiar.
type ExtBundle struct {
	Path     string
	Manifest Manifest
	// Encrypted: trae valores secretos, cifrados.
	Encrypted bool
	Items     []ExtBundleItem
	// Detail es la elegida (nil = ninguna).
	Detail   *ExtDetail
	Warnings []domain.Warning
}

// Inspect enseña qué trae un paquete y qué ejecuta, leyéndolo con lo mismo que
// Import. No pide la frase de paso ni instala nada; lo extraído vive en una
// carpeta temporal 0700 que se borra.
func (s *Skills) Inspect(ctx context.Context, req ExtInspectRequest) (_ *ExtBundle, err error) {
	dir, done, err := s.d.Hub.scratch()
	if err != nil {
		return nil, err
	}
	defer done(&err)
	b, err := s.bundles(dir).Extract(ctx, req.Path)
	if err != nil {
		return nil, fmt.Errorf("abrir el paquete %s: %w", text.Sanitize(req.Path), err)
	}
	defer func() { err = errors.Join(err, b.Close()) }()
	m := b.Manifest()
	if !m.IsExtensions() {
		return nil, errConversationsBundle
	}
	dec, err := decodeExtensions(b)
	if err != nil {
		return nil, fmt.Errorf("leer las extensiones del paquete: %w", err)
	}
	out := &ExtBundle{Path: req.Path, Manifest: m, Encrypted: hasBundleFile(m, extSecretsName)}
	if w, ok := extCrossOS(m.Source.OS, runtime.GOOS); ok {
		out.Warnings = append(out.Warnings, w)
	}
	for i := range dec.Payloads {
		p := &dec.Payloads[i]
		p.Ext = s.foreignRow(p.Ext)
		out.Items = append(out.Items, ExtBundleItem{Index: i + 1, Ext: p.Ext, Files: len(p.Files), Code: s.payloadCode(*p),
			SecretNames: dec.Names[i]})
	}
	i, err := bundleRef(out.Items, req)
	if err != nil || i < 0 {
		return out, err
	}
	out.Detail, err = s.bundleDetail(dec.Payloads[i], req.File)
	return out, err
}

// foreignRow es la fila de una que no está en este equipo: sin cuenta ni ruta,
// y con la descripción tapada.
func (s *Skills) foreignRow(x domain.Extension) domain.Extension {
	x.Account, x.Scope, x.Path, x.Project, x.Warnings, x.Removable = "", "", "", "", nil, false
	x.Description = s.d.Secrets.Redact(x.Description)
	return x
}

// payloadCode es qué ejecuta una carga, sin recortar.
func (s *Skills) payloadCode(p domain.ExtPayload) []string {
	code := s.allHints(p.Files)
	if len(code) == 0 && p.Ext.RunsCode {
		code = []string{s.d.Secrets.Redact(codeLine(p).Detail)}
	}
	return code
}

func (s *Skills) bundleDetail(p domain.ExtPayload, file string) (*ExtDetail, error) {
	out := &ExtDetail{Ext: p.Ext, Files: fileInfos(p.Files), Code: s.payloadCode(p), InBundle: true}
	var err error
	out.Content, err = s.content(p, file)
	return out, err
}

// bundleRef es la posición de la que se pide (-1 = ninguna).
func bundleRef(items []ExtBundleItem, req ExtInspectRequest) (int, error) {
	found := -1
	for i, it := range items {
		switch {
		case req.Ref == strconv.Itoa(it.Index):
			return i, nil
		case req.Ref != "" && it.Ext.Key == domain.NormalizeExtName(req.Ref):
			if found >= 0 {
				return -1, usageHint(text.Sanitize(req.Ref)+" está varias veces en el paquete: elige cuál por su número",
					" (míralos con «copysse ext inspect ARCHIVO»)")
			}
			found = i
		}
	}
	switch {
	case found >= 0:
		return found, nil
	case req.Ref != "":
		return -1, extNotFound("el paquete no trae %s", text.Sanitize(req.Ref))
	case len(items) == 1:
		return 0, nil
	case req.File != "":
		return -1, usageError("el paquete trae varias extensiones: di de cuál es el archivo (TIPO:NOMBRE o su número)")
	}
	return -1, nil
}
