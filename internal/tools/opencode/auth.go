package opencode

// app.AuthProvider sobre `opencode auth list/export/import`.

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strings"

	"copysse/internal/app"
	"copysse/internal/domain"
	"copysse/internal/infra/text"
)

// maxCredsSize limita lo que se acepta de `opencode auth export` (y al
// importar): unas credenciales nunca ocupan tanto.
const maxCredsSize = 4 << 20

// Status cuenta las credenciales de `opencode auth list` (sin secretos).
func (t *Tool) Status(ctx context.Context, _ domain.Account) (domain.AuthStatus, error) {
	in, err := t.Client.AuthList(ctx)
	if err != nil {
		return domain.AuthStatus{}, err
	}
	var methods []string
	n := 0
	for _, p := range in {
		for _, c := range p.Connections {
			n++
			methods = append(methods, fmt.Sprintf("%s (%s)", p.ID, c.Method))
		}
	}
	sort.Strings(methods)
	st := domain.AuthStatus{Verified: true, LoggedIn: n > 0, Method: strings.Join(dedupe(methods), ", ")}
	if n > 0 {
		st.Detail = text.Pluralf(n, "%d credencial", "%d credenciales") + " en " + text.Pluralf(len(in), "%d proveedor", "%d proveedores") +
			" (opencode auth switch cambia la activa)"
	}
	return st, nil
}

func dedupe(sorted []string) []string {
	var out []string
	for i, s := range sorted {
		if i == 0 || s != sorted[i-1] {
			out = append(out, s)
		}
	}
	return out
}

// Export lleva la salida de `opencode auth export` (JSON con los secretos de
// todas las credenciales) directamente a SecretPayload.Data, sin archivos
// intermedios ni logs. Solo admite el modo creds: opencode no usa tokens.
func (t *Tool) Export(ctx context.Context, acc domain.Account, mode domain.AuthMode) (domain.SecretPayload, []domain.Warning, error) {
	if mode != domain.AuthCreds {
		return domain.SecretPayload{}, nil, fmt.Errorf("opencode solo exporta credenciales (modo creds), no %q: %w", mode, app.ErrUnsupported)
	}
	data, err := t.exportCreds(ctx)
	if err != nil {
		return domain.SecretPayload{}, nil, err
	}
	warns := []domain.Warning{
		{Code: domain.WarnSensitive, Text: "la carga lleva TODAS las credenciales de opencode (todos los proveedores) en claro dentro del archivo cifrado"},
		{Code: domain.WarnCredsShared, Text: "los dos equipos comparten la sesión de las credenciales OAuth: si uno se " +
			"queda fuera, copysse te lo dirá en Gestión → Cuentas (o en copysse account list) y la vuelves a copiar"},
	}
	return domain.SecretPayload{Tool: domain.ToolOpenCode, Mode: domain.AuthCreds, Account: acc.Name, Data: data}, warns, nil
}

// exportCreds captura `opencode auth export` con límite y la valida.
func (t *Tool) exportCreds(ctx context.Context) (string, error) {
	w := &capWriter{max: maxCredsSize}
	err := t.Client.AuthExportTo(ctx, "", w)
	if w.over {
		return "", errTooBig
	}
	if err != nil {
		return "", err
	}
	data := strings.TrimSpace(w.buf.String())
	if data == "" || data == "[]" {
		return "", ErrNothingExported
	}
	if err := checkCreds(data); err != nil {
		return "", err
	}
	return data, nil
}

// Import pasa la carga a `opencode auth import` por stdin. opencode no pisa
// credenciales que ya existen, así que no hay nada que respaldar.
func (t *Tool) Import(ctx context.Context, _ domain.Account, p domain.SecretPayload) (*app.AuthImportResult, error) {
	if err := p.Validate(); err != nil {
		return nil, err
	}
	if p.Tool != domain.ToolOpenCode || p.Mode != domain.AuthCreds {
		return nil, fmt.Errorf("la carga no son credenciales de opencode (%s/%s)", p.Tool, p.Mode)
	}
	if err := checkCreds(p.Data); err != nil {
		return nil, err
	}
	n, err := t.Client.AuthImportFrom(ctx, strings.NewReader(p.Data))
	if err != nil {
		return nil, err
	}
	res := &app.AuthImportResult{Mode: domain.AuthCreds, Warnings: []domain.Warning{{Code: domain.WarnCredsShared,
		Text: "este equipo comparte la sesión de las credenciales OAuth con el de origen: si uno se queda fuera, " +
			"copysse te lo dirá en Gestión → Cuentas (o en copysse account list) y la vuelves a copiar"}}}
	if n.Imported > 0 {
		res.Written = []string{text.Pluralf(n.Imported, "almacén de credenciales de opencode (%d nueva)", "almacén de credenciales de opencode (%d nuevas)")}
	}
	if n.Skipped > 0 {
		res.Warnings = append(res.Warnings, domain.Warning{Code: domain.WarnPartial,
			Text: text.Pluralf(n.Skipped, "opencode no pisa credenciales que ya tiene: %d omitida", "opencode no pisa credenciales que ya tiene: %d omitidas")})
	}
	return res, nil
}

// checkCreds exige un array JSON de tamaño razonable. Los errores nunca
// muestran el contenido.
func checkCreds(data string) error {
	if len(data) > maxCredsSize {
		return errTooBig
	}
	s := strings.TrimSpace(data)
	if !strings.HasPrefix(s, "[") || !json.Valid([]byte(s)) {
		return errors.New("las credenciales de opencode no son una lista JSON válida")
	}
	return nil
}
