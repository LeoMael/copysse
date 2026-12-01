package app

import (
	"context"
	"errors"
	"fmt"
	"runtime"
	"sort"

	"copysse/internal/domain"
	"copysse/internal/infra/extkit"
)

var errConversationsBundle = errors.New("el paquete lleva conversaciones, no extensiones: impórtalo con «session import»")

// Import instala las extensiones de un paquete .copysse de extensiones con
// el mismo flujo que Transfer: planifica con el ExtensionWriter del destino,
// muestra el plan a c (si es Reviewer), pide las confirmaciones (también la
// de ejecutar código) e instala con Installer. Los valores secretos del
// paquete solo se descifran con Install.WithSecrets y solo después de que el
// usuario haya aceptado el plan (SecretVault pide entonces la frase de paso;
// si cancela, nunca se pide): el plan se muestra con los nombres de las
// variables, que están en el índice. Sin WithSecrets, los MCP quedan con
// ${NOMBRE}.
func (e *Extensions) Import(ctx context.Context, req ExtImportRequest, c Confirmer) (res *ExtTransferResult, err error) {
	if c == nil {
		return nil, fmt.Errorf("%w: falta Confirmer", ErrMisconfig)
	}
	b, err := e.d.Bundles.Extract(ctx, req.Path)
	if err != nil {
		return nil, fmt.Errorf("abrir el paquete %s: %w", req.Path, err)
	}
	defer func() {
		if cerr := b.Close(); cerr != nil {
			err = errors.Join(err, fmt.Errorf("borrar la carpeta temporal del paquete: %w", cerr))
		}
	}()
	m := b.Manifest()
	if !m.IsExtensions() {
		return nil, errConversationsBundle
	}
	if req.To.Tool == "" {
		req.To.Tool = m.Tool
	}
	w, dst, err := e.writerFor(ctx, req.To)
	if err != nil {
		return nil, err
	}
	in, err := e.importPlanInput(b, req)
	if err != nil {
		return nil, err
	}
	in.pv.To, in.pv.DryRun = &ExtEnd{Tool: dst.Tool, Account: dst}, req.DryRun
	return e.install(ctx, in.pv, w, in.ps, req.Install, c, in.reveal)
}

// importInput es lo que sale de leer un paquete para importarlo: la vista
// previa, las cargas elegidas y cómo descifrar sus secretos más tarde (nil si
// no hay que hacerlo).
type importInput struct {
	pv     *ExtPreview
	ps     []domain.ExtPayload
	reveal secretReveal
}

// importPlanInput decodifica el paquete y elige lo que se instala; arma la
// vista previa con el origen. No descifra nada: con --with-secrets las
// cargas llevan por ahora un valor de relleno (${NOMBRE}) para que el plan
// sea el definitivo; los valores se descifran después de confirmar.
func (e *Extensions) importPlanInput(b ExtractedBundle, req ExtImportRequest) (*importInput, error) {
	m := b.Manifest()
	dec, err := decodeExtensions(b)
	if err != nil {
		return nil, fmt.Errorf("leer las extensiones del paquete: %w", err)
	}
	ps, idx, err := selectPayloads(dec, req.Select)
	if err != nil {
		return nil, err
	}
	names := selectedNames(dec.Names, idx)
	sealed := hasBundleFile(m, extSecretsName)
	var ws []domain.Warning
	in := &importInput{ps: ps}
	switch {
	case req.Install.WithSecrets && sealed:
		placeholderSecrets(ps, dec.Names, idx)
		in.reveal = e.revealer(b, dec, idx)
	case req.Install.WithSecrets && len(allNames(dec.Names)) > 0:
		ws = append(ws, domain.Warning{Code: domain.WarnNotIncluded,
			Text: "pediste --with-secrets, pero el paquete se exportó sin valores secretos: quedarán como ${NOMBRE}"})
	}
	_, values := prepareSecrets(ps, req.Install.WithSecrets)
	ws = append(ws, secretWarning(names, values, false)...)
	if w, ok := extCrossOS(m.Source.OS, runtime.GOOS); ok {
		ws = append(ws, w)
	}
	in.pv = &ExtPreview{Action: ExtActionImport, From: &ExtEnd{Tool: m.Tool}, Items: e.payloadRows(ps), Warnings: ws,
		SecretNames: names, WithSecrets: values, Encrypted: sealed, Manifest: &m}
	return in, nil
}

// placeholderSecrets pone en cada carga elegida un valor de relleno
// (${NOMBRE}) por variable con secreto del índice, para planificar sin
// descifrar. Nunca se escribe: revealer los sustituye antes de instalar.
func placeholderSecrets(ps []domain.ExtPayload, names map[int][]string, idx []int) {
	for j, i := range idx {
		ps[j].Secrets = nil
		for _, n := range names[i] {
			ps[j].Secrets = append(ps[j].Secrets, domain.SecretRef{Name: n, Value: "${" + n + "}"})
		}
	}
}

// revealer descifra los secretos del paquete (SecretVault pide la frase de
// paso) y los pone en las cargas elegidas, que ocupan las posiciones idx del
// índice.
func (e *Extensions) revealer(b ExtractedBundle, dec *decodedBundle, idx []int) secretReveal {
	return func(ctx context.Context, ps []domain.ExtPayload) error {
		if _, err := e.unsealSecrets(ctx, b, dec.Payloads); err != nil {
			return err
		}
		for j, i := range idx {
			ps[j].Secrets = dec.Payloads[i].Secrets
		}
		return nil
	}
}

// extCrossOS avisa de que un paquete de otro sistema trae rutas absolutas
// que no se traducen.
func extCrossOS(src, local string) (domain.Warning, bool) {
	if src == "" || src == local {
		return domain.Warning{}, false
	}
	return domain.Warning{Code: domain.WarnCrossOS, Text: fmt.Sprintf(
		"el paquete viene de %s y este equipo es %s: las rutas absolutas dentro de comandos y configuraciones no se traducen",
		src, local)}, true
}

// selectPayloads elige del paquete lo que pide sel (vacía = todo) y las
// posiciones que ocupaban en el índice.
func selectPayloads(dec *decodedBundle, sel ExtSelection) ([]domain.ExtPayload, []int, error) {
	if len(sel.Refs) == 0 && len(sel.Kinds) == 0 {
		idx := make([]int, len(dec.Payloads))
		for i := range idx {
			idx[i] = i
		}
		return append([]domain.ExtPayload(nil), dec.Payloads...), idx, nonEmpty(dec.Payloads)
	}
	if err := sel.validate(); err != nil {
		return nil, nil, err
	}
	var ps []domain.ExtPayload
	var idx []int
	for i, p := range dec.Payloads {
		if sel.matches(p.Ext) {
			ps, idx = append(ps, p), append(idx, i)
		}
	}
	for _, r := range sel.Refs {
		if !refInPayloads(ps, r) {
			return nil, nil, extNotFound("el paquete no trae %s", r.Key())
		}
	}
	return ps, idx, nonEmpty(ps)
}

func nonEmpty(ps []domain.ExtPayload) error {
	if len(ps) == 0 {
		return fmt.Errorf("el paquete no trae extensiones que instalar: %w", ErrNoExtensions)
	}
	return nil
}

// matches dice si e entra en la selección (por referencia o por tipo).
func (s ExtSelection) matches(e domain.Extension) bool {
	if len(s.Kinds) > 0 {
		return extkit.Wanted(s.Kinds, e.Kind)
	}
	for _, r := range s.Refs {
		if refMatches(r, e) {
			return true
		}
	}
	return false
}

func refMatches(r domain.ExtRef, e domain.Extension) bool {
	return e.Key == r.Key() && (r.Origin == "" || e.Origin == r.Origin) && (r.Project == "" || e.Project == r.Project) &&
		(r.Scope == "" || e.Scope == r.Scope)
}

func refInPayloads(ps []domain.ExtPayload, r domain.ExtRef) bool {
	for _, p := range ps {
		if refMatches(r, p.Ext) {
			return true
		}
	}
	return false
}

// payloadRows son las filas de ps, con la descripción tapada.
func (e *Extensions) payloadRows(ps []domain.ExtPayload) []domain.Extension {
	out := make([]domain.Extension, len(ps))
	for i, p := range ps {
		out[i] = p.Ext
		out[i].Description = e.redact(p.Ext.Description)
	}
	return out
}

func allNames(m map[int][]string) []string {
	idx := make([]int, 0, len(m))
	for i := range m {
		idx = append(idx, i)
	}
	return selectedNames(m, idx)
}

// selectedNames son los nombres de variables con secreto (sin repetir, en
// orden) de las extensiones en las posiciones idx.
func selectedNames(m map[int][]string, idx []int) []string {
	seen := map[string]bool{}
	var out []string
	for _, i := range idx {
		for _, n := range m[i] {
			if !seen[n] {
				seen[n] = true
				out = append(out, n)
			}
		}
	}
	sort.Strings(out)
	return out
}
