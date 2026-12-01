package app

import (
	"context"
	"fmt"
	"strings"

	"copysse/internal/domain"
	"copysse/internal/infra/extkit"
	"copysse/internal/infra/text"
)

// ExtPushRequest es `ext push`: sube extensiones de una cuenta al espacio
// personal. Select elige (o Fav, las favoritas que tenga la cuenta).
type ExtPushRequest struct {
	Hub    HubTarget
	From   Target
	Select ExtSelection
	Fav    bool
	// Replace sube también las que se separaron: la del servidor sigue como
	// versión anterior.
	Replace bool
	// WithSecrets sube también las que llevan posibles secretos.
	WithSecrets bool
	DryRun      bool
}

// ExtPushPreview es lo que va a subir Push.
type ExtPushPreview struct {
	Server    domain.Server
	Account   domain.Account
	Items     []HubExtLine // se suben
	Kept      []HubExtLine // se separaron, o el servidor tiene otra más nueva: no se tocan
	Skipped   []HubExtLine // no se pueden subir (Note dice por qué)
	Unchanged int
	Replace   bool
	DryRun    bool
	Warnings  []domain.Warning
}

func (*ExtPushPreview) isPreview() {}

// ExtPushResult es el resultado de Push.
type ExtPushResult struct {
	Server    string
	Rev       int
	Pushed    []HubExtLine
	Kept      []HubExtLine
	Skipped   []HubExtLine
	Unchanged int
	DryRun    bool
	Preview   *ExtPushPreview
}

// extPushItem es una extensión de aquí frente al servidor.
type extPushItem struct {
	payload domain.ExtPayload
	place   string
	key     string
	line    HubExtLine
	seen    string // objeto de la última versión del servidor ("" = no estaba)
	sealed  *sealedExt
}

// Push sube al espacio personal las extensiones elegidas que cambiaron, cada
// una como una versión nueva. Lo que se separó, o es más nuevo allí, no se
// toca salvo con Replace. Nunca van los posibles secretos sin WithSecrets.
func (s *Skills) Push(ctx context.Context, req ExtPushRequest, c Confirmer) (res *ExtPushResult, err error) {
	if c == nil {
		return nil, fmt.Errorf("%w: falta Confirmer", ErrMisconfig)
	}
	h := s.d.Hub
	v, err := h.openExts(ctx, req.Hub)
	if err != nil {
		return nil, err
	}
	src, missing, err := s.pushSource(ctx, req)
	if err != nil {
		return nil, err
	}
	pv := &ExtPushPreview{Server: v.srv, Account: src.acc, Skipped: missing, Replace: req.Replace, DryRun: req.DryRun}
	items, err := s.pushItems(ctx, v.view, src, req, pv)
	if err != nil {
		return nil, err
	}
	pv.Warnings = pushExtWarnings(pv)
	res = &ExtPushResult{Server: v.srv.Name, Rev: v.head.Rev, Kept: pv.Kept, Skipped: pv.Skipped, Unchanged: pv.Unchanged,
		DryRun: req.DryRun, Preview: pv}
	if req.DryRun || len(items) == 0 {
		return res, review(ctx, c, pv)
	}
	if err := gateAsk(ctx, c, pv, pushExtAsks(pv)...); err != nil {
		return nil, err
	}
	if err := h.createExts(ctx, s.d.Admin, v); err != nil {
		return nil, err
	}
	dir, done, err := h.scratch()
	if err != nil {
		return nil, err
	}
	defer done(&err)
	return res, s.pushExts(ctx, v, src, items, dir, res)
}

// pushSource lee lo elegido de la cuenta. Con Fav, las favoritas que tenga;
// las que no, se devuelven aparte.
func (s *Skills) pushSource(ctx context.Context, req ExtPushRequest) (*extSource, []HubExtLine, error) {
	var missing []HubExtLine
	if req.Fav {
		favs, err := s.FavoriteList(ctx)
		if err != nil {
			return nil, nil, err
		}
		loc := s.locals()
		for _, r := range favs {
			row, err := loc.find(ctx, req.From, r.Key())
			switch {
			case err != nil:
				return nil, nil, err
			case row == nil:
				missing = append(missing, HubExtLine{Tool: req.From.Tool, Kind: r.Kind, Name: r.Name, Status: SyncNone,
					Note: "es favorita, pero no está en esta cuenta"})
			default:
				req.Select.Refs = append(req.Select.Refs, domain.ExtRef{Kind: row.Kind, Name: row.Name, Origin: domain.OriginUser})
			}
		}
		if len(req.Select.Refs) == 0 {
			return nil, nil, usageError("ninguna favorita está en esta cuenta de %s", req.From.Tool)
		}
	}
	src, err := s.d.Ext.readSource(ctx, req.From, req.Select, false)
	return src, missing, err
}

// pushItems clasifica lo leído: rellena la vista previa y devuelve lo que se
// sube.
func (s *Skills) pushItems(ctx context.Context, v *view, src *extSource, req ExtPushRequest, pv *ExtPushPreview) ([]extPushItem, error) {
	var out []extPushItem
	rows := map[string]domain.Extension{}
	for _, x := range src.items {
		rows[x.Key] = x
	}
	for _, p := range src.payloads {
		it, err := s.pushItem(ctx, v, src, rows[p.Ext.Key], p)
		if err != nil {
			return nil, err
		}
		switch {
		case it.line.Status == SyncUpToDate:
			pv.Unchanged++
		case it.line.Note != "":
			pv.Skipped = append(pv.Skipped, it.line)
		case len(it.line.Secrets) > 0 && !req.WithSecrets:
			it.line.Note = "lleva posibles secretos"
			pv.Skipped = append(pv.Skipped, it.line)
		case (it.line.Status == SyncDiverged || it.line.Status == SyncServerNewer) && !req.Replace:
			pv.Kept = append(pv.Kept, it.line)
		default:
			pv.Items = append(pv.Items, it.line)
			out = append(out, it)
		}
	}
	return out, nil
}

func (s *Skills) pushItem(ctx context.Context, v *view, src *extSource, row domain.Extension, p domain.ExtPayload) (extPushItem, error) {
	it := extPushItem{payload: p, place: extPlace(src.acc.Tool, src.acc.Name, row.Scope),
		key: domain.HubExtKey(src.acc.Tool, row.Kind, row.Name)}
	x := v.index.Exts[it.key]
	it.line = HubExtLine{Tool: src.acc.Tool, Kind: row.Kind, Name: row.Name, Description: row.Description, Scope: row.Scope}
	if x.Head() != nil {
		it.line, it.seen = extLine(x), x.Head().Object
		it.line.Description, it.line.Scope = row.Description, row.Scope
	}
	if row.Scope != domain.ScopeMachine {
		it.line.Account = src.acc.Name
	}
	it.line.Bytes, it.line.Files, it.line.Code = extkit.TreeSize(p.Files), len(p.Files), s.codeHints(p.Files)
	it.line.RunsCode = row.RunsCode || len(it.line.Code) > 0
	if p.MCP != nil || p.Plugin != nil || len(p.Files) == 0 {
		it.line.Note = "todavía no se puede llevar al servidor"
		return it, nil
	}
	it.line.Status = classifyExt(extkit.HashTree(p.Files), extBase(v, it.place, it.key), x.Head())
	secrets, err := s.payloadSecrets(ctx, p, row)
	it.line.Secrets, it.line.WithSecrets = secrets, len(secrets) > 0
	return it, err
}

// Tipos de posible secreto que no salen del buscador de secretos.
const (
	secretEnvFile  = "env_file"    // un archivo .env entero
	secretDeclared = "may_contain" // la herramienta dice que puede llevarlos
)

// payloadSecrets son los posibles secretos de los archivos de p: los que
// reconoce el buscador (leer un .env no es llevarlo), un archivo .env y lo
// que la herramienta marca como que puede llevarlos.
func (s *Skills) payloadSecrets(ctx context.Context, p domain.ExtPayload, row domain.Extension) ([]domain.SecretCount, error) {
	var entries []ExportEntry
	env := 0
	for _, f := range p.Files {
		entries = append(entries, ExportEntry{Dst: f.Path, Data: append([]byte{}, f.Data...)})
		base := strings.ToLower(f.Path[strings.LastIndex(f.Path, "/")+1:])
		if base == ".env" || strings.HasPrefix(base, ".env.") && !exampleEnvFile[base] {
			env++
		}
	}
	found, err := s.d.Secrets.ScanSecrets(ctx, entries)
	if err != nil {
		return nil, fmt.Errorf("buscar posibles secretos en %s: %w", row.Key, err)
	}
	var out []domain.SecretCount
	for _, c := range found {
		if c.Kind != domain.SecretDotEnv {
			out = append(out, c)
		}
	}
	if env > 0 {
		out = append(out, domain.SecretCount{Kind: secretEnvFile, Count: env})
	}
	if row.HasSecrets || len(p.Secrets) > 0 {
		out = append(out, domain.SecretCount{Kind: secretDeclared, Count: 1})
	}
	return out, nil
}

// exampleEnvFile son plantillas de .env, que no llevan secretos.
var exampleEnvFile = map[string]bool{".env.example": true, ".env.sample": true, ".env.template": true, ".env.dist": true,
	".env.defaults": true}

// pushExtWarnings son los avisos de lo que no se sube.
func pushExtWarnings(pv *ExtPushPreview) []domain.Warning {
	out := keptWarnings(pv.Kept)
	for _, l := range pv.Skipped {
		code := domain.WarnExtSkipped
		if l.WithSecrets {
			code = domain.WarnSecrets
		}
		out = append(out, domain.Warning{Code: code, Text: fmt.Sprintf("%s no se sube: %s", l.Key(), l.Note)})
	}
	return out
}

// keptWarnings avisa de cada una que no se toca por no pisar nada.
func keptWarnings(kept []HubExtLine) []domain.Warning {
	var out []domain.Warning
	for _, l := range kept {
		why := "cambió aquí y en el servidor (se separaron)"
		switch {
		case l.Action == ExtKeep && l.Note != "": // lo dice su destino (p. ej. es un enlace)
			why = l.Note
		case l.Status == SyncServerNewer:
			why = "en el servidor hay una versión más nueva"
		case l.Status == SyncLocalNewer:
			why = "aquí hay una más nueva que la del servidor"
		}
		out = append(out, domain.Warning{Code: domain.WarnExtKept, Text: l.Key() + " no se toca: " + why})
	}
	return out
}

// pushExtAsks: la de subir y, si viajan posibles secretos, la de peligro.
func pushExtAsks(pv *ExtPushPreview) []domain.Confirmation {
	var asks []domain.Confirmation
	secrets := 0
	for _, l := range pv.Items {
		if l.WithSecrets {
			secrets++
		}
	}
	if secrets > 0 {
		asks = append(asks, domain.Confirmation{ID: domain.ConfirmWithSecrets, Danger: true, Text: text.Pluralf(secrets,
			"%d extensión lleva posibles secretos y viajará entera", "%d extensiones llevan posibles secretos y viajarán enteras") +
			" (cifrada para tu espacio). ¿Continuar?"})
	}
	return append(asks, domain.Confirmation{ID: domain.ConfirmExtPush, Text: fmt.Sprintf("¿Subir %s a tu espacio de %s?",
		text.Pluralf(len(pv.Items), "%d extensión", "%d extensiones"), pv.Server.Name)})
}
