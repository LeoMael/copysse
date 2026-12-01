package app

import (
	"context"
	"fmt"
	"slices"
	"strings"

	"copysse/internal/domain"
	"copysse/internal/infra/secretname"
	"copysse/internal/infra/text"
)

// Posibles secretos dentro de los archivos de una extensión que sale de este
// equipo (al servidor o a un paquete).

// Tipos de posible secreto que no salen del buscador de secretos.
const (
	secretNamedFile = "secret_file" // un archivo que suele llevar secretos (.env, credentials…)
	secretDeclared  = "may_contain" // la herramienta dice que puede llevarlos
)

// fileSecrets son los posibles secretos de los archivos de p: los que
// reconoce el buscador (leer un .env no es llevarlo) y los archivos que por su
// nombre suelen llevarlos (de la documentación y del código decide el
// contenido). Sin buscador (s nil), solo los segundos.
func fileSecrets(ctx context.Context, s SecretScanner, p domain.ExtPayload) ([]domain.SecretCount, error) {
	var entries []ExportEntry
	named := 0
	for _, f := range p.Files {
		entries = append(entries, ExportEntry{Dst: f.Path, Data: append([]byte{}, f.Data...)})
		if secretname.SensitiveData(f.Path) && !secretname.Example(f.Path) {
			named++
		}
	}
	var out []domain.SecretCount
	if s != nil {
		found, err := s.ScanSecrets(ctx, entries)
		if err != nil {
			return nil, fmt.Errorf("buscar posibles secretos en %s: %w", p.Ext.Key, err)
		}
		for _, c := range found {
			if c.Kind != domain.SecretDotEnv {
				out = append(out, c)
			}
		}
	}
	if named > 0 {
		out = append(out, domain.SecretCount{Kind: secretNamedFile, Count: named})
	}
	return out, nil
}

// secretSummary es «tipo (recuento), …».
func secretSummary(cs []domain.SecretCount) string {
	parts := make([]string, 0, len(cs))
	for _, c := range cs {
		parts = append(parts, fmt.Sprintf("%s (%d)", c.Kind, c.Count))
	}
	return strings.Join(parts, ", ")
}

// dropSecretFiles aparta del origen lo que no se guarda en un paquete: lo que
// lleva posibles secretos en sus archivos, salvo lo que pida req. Devuelve lo
// que llevan las que sí van, una línea por extensión, y las apartadas.
func (e *Extensions) dropSecretFiles(ctx context.Context, src *extSource, req ExtExportRequest) (plain, omitted []string, err error) {
	drop := map[domain.ExtRef]bool{}
	var kept []domain.ExtPayload
	used := map[string]bool{}
	for _, p := range src.payloads {
		found, err := fileSecrets(ctx, e.d.Secrets, p)
		if err != nil {
			return nil, nil, err
		}
		stop := found
		if rest, ok := withoutAllowed(p, req.WithFiles, used); ok {
			if stop, err = fileSecrets(ctx, e.d.Secrets, rest); err != nil {
				return nil, nil, err
			}
		}
		switch {
		case len(stop) > 0 && !req.WithSecrets:
			drop[p.Ext.Place()] = true
			omitted = append(omitted, p.Ext.Key)
			src.warnings = append(src.warnings, domain.Warning{Code: domain.WarnSecrets, Text: fmt.Sprintf(
				"%s no se guarda: sus archivos llevan posibles secretos: %s", p.Ext.Key, secretSummary(stop))})
			continue
		case len(found) > 0:
			plain = append(plain, p.Ext.Key+": "+secretSummary(found))
		}
		kept = append(kept, p)
	}
	for _, ref := range req.WithFiles {
		if !used[ref] {
			return nil, nil, usageError("%s no está entre lo elegido", text.Sanitize(ref))
		}
	}
	if len(kept) == 0 {
		return nil, nil, usageHint("todo lo elegido lleva posibles secretos en sus archivos: no se guardó nada",
			" (con --with-files TIPO:NOMBRE se guarda igualmente)")
	}
	src.drop(drop, kept)
	return plain, omitted, nil
}

// drop deja en src solo kept; gone son las apartadas.
func (src *extSource) drop(gone map[domain.ExtRef]bool, kept []domain.ExtPayload) {
	src.items = slices.DeleteFunc(slices.Clone(src.items), func(x domain.Extension) bool { return gone[x.Place()] })
	src.payloads = kept
}

// withoutAllowed es p sin los archivos que allowed da por buenos (todos, si la
// nombra entera) y si nombra alguno; en used apunta las referencias usadas.
func withoutAllowed(p domain.ExtPayload, allowed []string, used map[string]bool) (domain.ExtPayload, bool) {
	files := slices.Clone(p.Files)
	for _, ref := range allowed {
		rest, ok := strings.CutPrefix(ref, p.Ext.Key)
		file, isFile := strings.CutPrefix(rest, "/")
		if !ok || rest != "" && !isFile {
			continue
		}
		before := len(files)
		files = slices.DeleteFunc(files, func(f domain.PayloadFile) bool { return !isFile || f.Path == file })
		used[ref] = used[ref] || !isFile || len(files) < before
	}
	found := len(files) < len(p.Files)
	p.Files = files
	return p, found
}

// exportSecretsAsk es la confirmación de peligro de guardar secretos: los de
// un MCP van cifrados; los de dentro de los archivos, no.
func exportSecretsAsk(values bool, plain []string) (domain.Confirmation, bool) {
	var what []string
	if values {
		what = append(what, "El paquete llevará valores secretos (cifrados con una frase de paso).")
	}
	if n := len(plain); n > 0 {
		what = append(what, text.Pluralf(n, "%d extensión lleva posibles secretos en sus archivos, que irán SIN cifrar",
			"%d extensiones llevan posibles secretos en sus archivos, que irán SIN cifrar")+" ("+text.Sanitize(strings.Join(plain, "; "))+").")
	}
	return domain.Confirmation{ID: domain.ConfirmWithSecrets, Danger: true, Text: strings.Join(what, " ") + " ¿Continuar?"}, len(what) > 0
}
