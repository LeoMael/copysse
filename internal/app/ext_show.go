package app

import (
	"bytes"
	"context"
	"fmt"
	"sort"
	"unicode/utf8"

	"copysse/internal/domain"
	"copysse/internal/infra/extkit"
)

// maxExtContent limita el contenido que se enseña de un archivo.
const maxExtContent = 256 << 10

// ExtShowRequest pide ver una extensión: Pick con una sola referencia.
type ExtShowRequest struct {
	Pick ExtPick
	// File es el archivo a leer, por su ruta en la extensión ("" = el
	// principal: SKILL.md, o el único archivo).
	File string
}

// ExtFileInfo es un archivo de una extensión.
type ExtFileInfo struct {
	Path       string
	Size       int64
	Executable bool
	Binary     bool
}

// ExtContent es el contenido de un archivo, no confiable y con los posibles
// secretos tapados. Truncated: solo el principio. Sin Text si es binario.
type ExtContent struct {
	Path      string
	Text      string
	Binary    bool
	Truncated bool
	Redacted  bool
}

// ExtDetail son los datos, los archivos y el contenido de una extensión.
type ExtDetail struct {
	Account  domain.Account
	Ext      domain.Extension
	Files    []ExtFileInfo
	Content  *ExtContent // nil si solo se muestra (no hay archivos que leer)
	Code     []string    // qué ejecuta
	Favorite bool
	// InBundle: está en un paquete (Inspect), no en este equipo.
	InBundle bool
	// Remote, en RemoteShow, es lo que dice el servidor de ella (nil en Show).
	Remote   *HubExtLine
	Warnings []domain.Warning
}

// Show enseña una extensión. Los archivos los lee el adaptador sin seguir
// enlaces fuera de ella; el pedido se busca entre ellos, nunca en disco.
func (s *Skills) Show(ctx context.Context, req ExtShowRequest) (*ExtDetail, error) {
	if len(req.Pick.Refs) != 1 {
		return nil, usageError("elige una sola extensión")
	}
	t, acc, rows, err := s.rows(ctx, req.Pick)
	if err != nil {
		return nil, err
	}
	row := rows[0]
	out := &ExtDetail{Account: acc, Ext: row, Warnings: row.Warnings}
	if out.Favorite, err = s.isFavorite(ctx, row.Key); err != nil {
		return nil, err
	}
	if row.Transfer == domain.TransferInfo {
		if req.File != "" {
			return nil, usageError("%s solo se muestra: copysse no lee sus archivos", row.Key)
		}
		return out, nil
	}
	p, ws, err := readOne(ctx, t, acc, row)
	if err != nil {
		return nil, err
	}
	out.Warnings = mergeWarnings(out.Warnings, ws)
	out.Files, out.Code = fileInfos(p.Files), s.allHints(p.Files)
	out.Content, err = s.content(p, req.File)
	return out, err
}

// readOne lee la carga de una fila.
func readOne(ctx context.Context, t Tool, acc domain.Account, row domain.Extension) (domain.ExtPayload, []domain.Warning, error) {
	rd, ok := As[ExtensionReader](t)
	if !ok {
		return domain.ExtPayload{}, nil, fmt.Errorf("leer extensiones con %s: %w", acc.Tool, ErrUnsupported)
	}
	ps, ws, err := readPayloads(ctx, rd, acc, []domain.Extension{row})
	if err != nil {
		return domain.ExtPayload{}, nil, err
	}
	if ps[0].Ext.Hash != row.Hash {
		return domain.ExtPayload{}, nil, fmt.Errorf("%w (%s): vuelve a intentarlo", ErrExtChanged, row.Key)
	}
	return ps[0], ws, nil
}

func fileInfos(files []domain.PayloadFile) []ExtFileInfo {
	out := make([]ExtFileInfo, 0, len(files))
	for _, f := range files {
		out = append(out, ExtFileInfo{Path: f.Path, Size: int64(len(f.Data)), Executable: f.Executable(), Binary: isBinary(f.Data)})
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Path < out[j].Path })
	return out
}

// content es el archivo pedido (o el principal) de la carga.
func (s *Skills) content(p domain.ExtPayload, file string) (*ExtContent, error) {
	i := 0
	switch {
	case file != "":
		if i = extkit.FileIndex(p.Files, file); i < 0 {
			return nil, usageError("%s no tiene ese archivo: %q", p.Ext.Key, file)
		}
	case len(p.Files) == 0:
		return nil, nil
	case len(p.Files) > 1:
		if i = extkit.FileIndex(p.Files, "SKILL.md"); i < 0 {
			i = 0
		}
	}
	return s.contentOf(p.Files[i], p.Secrets), nil
}

func (s *Skills) contentOf(f domain.PayloadFile, secrets []domain.SecretRef) *ExtContent {
	out := &ExtContent{Path: f.Path, Binary: isBinary(f.Data)}
	if out.Binary {
		return out
	}
	// Se tapa antes de recortar: un secreto partido por el corte no casaría.
	plain := redactSecrets(string(f.Data), secrets)
	shown := redactSecrets(s.d.Secrets.Redact(plain), secrets)
	out.Redacted = shown != string(f.Data)
	if len(shown) > maxExtContent {
		shown, out.Truncated = shown[:maxExtContent], true
		for !utf8.ValidString(shown) {
			shown = shown[:len(shown)-1]
		}
	}
	out.Text = shown
	return out
}

// isBinary: no es texto UTF-8 o trae NUL.
func isBinary(data []byte) bool { return !utf8.Valid(data) || bytes.IndexByte(data, 0) >= 0 }

// mergeWarnings une avisos sin repetir.
func mergeWarnings(a, b []domain.Warning) []domain.Warning {
	seen := map[domain.Warning]bool{}
	var out []domain.Warning
	for _, w := range append(append([]domain.Warning(nil), a...), b...) {
		if !seen[w] {
			seen[w] = true
			out = append(out, w)
		}
	}
	return out
}

// codeHints es extkit.CodeHints sin posibles secretos (para un plan).
func (s *Skills) codeHints(files []domain.PayloadFile) []string {
	return extkit.CodeHints(files, s.d.Secrets.Redact)
}

// allHints es extkit.AllCodeHints sin posibles secretos.
func (s *Skills) allHints(files []domain.PayloadFile) []string {
	return extkit.AllCodeHints(files, s.d.Secrets.Redact)
}
