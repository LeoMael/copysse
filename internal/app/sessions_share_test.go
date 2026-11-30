package app

import (
	"context"
	"errors"
	"strings"
	"testing"

	"copysse/internal/app/apptest"
	"copysse/internal/domain"
)

// scrubTool es fullTool con ShareScrubber: tapa "privado".
type scrubTool struct{ *fullTool }

func (scrubTool) ShareFilter(_ string, r ShareRules) func([]byte) []byte {
	st := r.Stats
	return func(line []byte) []byte {
		if !strings.Contains(string(line), "privado") {
			return line
		}
		st.Memory++
		st.AddOther("contexto")
		return []byte(domain.ShareMarker)
	}
}

// fakeScanner cuenta las líneas (ya filtradas) con "llave" y la tapa.
type fakeScanner struct{ lines []string }

func (f *fakeScanner) ScanSecrets(_ context.Context, es []ExportEntry) ([]domain.SecretCount, error) {
	n := 0
	for _, e := range es {
		for _, l := range strings.Split(string(e.Data), "\n") {
			if e.Filter != nil {
				l = string(e.Filter([]byte(l)))
			}
			f.lines = append(f.lines, l)
			n += strings.Count(l, "llave")
		}
	}
	if n == 0 {
		return nil, nil
	}
	return []domain.SecretCount{{Kind: domain.SecretAWS, Count: n}}, nil
}

func (f *fakeScanner) Redact(s string) string { return strings.ReplaceAll(s, "llave", "[tapado]") }

func shareEnv(scrubs bool) (*sessionsEnv, *fakeScanner) {
	e := newSessionsEnv()
	plan := exportPlan()
	plan.Sessions[0].Title = "mi llave"
	plan.Sessions[0].Extra = map[string]string{domain.ExtraAccountUUID: "u-1"}
	plan.Entries = []ExportEntry{{Data: []byte("privado\nllave"), Dst: "claude/s1.jsonl"}}
	e.tool.exportPlan = plan
	var t Tool = e.tool
	if scrubs {
		t = scrubTool{e.tool}
	}
	sc := &fakeScanner{}
	e.svc.d.Tools, e.svc.d.Secrets = apptest.Source[Tool]{t}, sc
	e.bundles.view = &fakeView{}
	return e, sc
}

func warned(ws []domain.Warning, code, part string) bool {
	for _, w := range ws {
		if w.Code == code && strings.Contains(w.Text, part) {
			return true
		}
	}
	return false
}

// Para otra persona: los registros pasan por el filtro, la memoria y los
// checkpoints quedan fuera y la vista previa dice lo tapado y los posibles
// secretos antes de escribir.
func TestExportShare(t *testing.T) {
	e, sc := shareEnv(true)
	req := ExportRequest{Share: true, WithMemory: true, WithCheckpoints: true}
	res, err := e.svc.ExportSessions(context.Background(), Target{Tool: domain.ToolClaude}, req, e.cf)
	if err != nil {
		t.Fatal(err)
	}
	pv := res.Preview
	if pv.Share.Memory != 1 || pv.Share.Other["contexto"] != 1 || domain.SecretTotal(pv.Secrets) != 1 || !pv.ForOther {
		t.Errorf("vista previa: %+v %+v", pv.Share, pv.Secrets)
	}
	if strings.Contains(strings.Join(sc.lines, "\n"), "privado") {
		t.Error("el detector miró lo que se tapa")
	}
	ws := pv.Plan.Warnings
	for _, w := range [][2]string{{domain.WarnNotIncluded, "memoria"}, {domain.WarnNotIncluded, "checkpoints"},
		{domain.WarnShare, "/home/u/mi proyecto"}, {domain.WarnSecrets, "1 línea"}, {domain.WarnShareScrub, "contexto"}} {
		if !warned(ws, w[0], w[1]) {
			t.Errorf("falta el aviso %v en %+v", w, ws)
		}
	}
	entry := e.bundles.entries[0][0]
	if entry.Filter == nil || string(entry.Filter([]byte("privado"))) != domain.ShareMarker || pv.Share.Memory != 1 {
		t.Error("el archivo no lleva el filtro, o escribirlo cambia la vista previa")
	}
	s := e.bundles.wrote[0].Sessions[0]
	if s.Title != "mi [tapado]" || s.Extra[domain.ExtraAccountUUID] != "" {
		t.Errorf("manifiesto: %+v", s)
	}
	if got := e.conf.AskedIDs(); len(got) != 1 || got[0] != domain.ConfirmCreate {
		t.Errorf("preguntas: %v", got)
	}
}

// Sin Share, nada cambia: ni filtros ni avisos, aunque haya detector.
func TestExportOwnUnchanged(t *testing.T) {
	e, sc := shareEnv(true)
	res, err := e.svc.ExportSessions(context.Background(), Target{Tool: domain.ToolClaude}, ExportRequest{}, e.cf)
	if err != nil {
		t.Fatal(err)
	}
	if res.Preview.Share != nil || len(sc.lines) != 0 || e.bundles.entries[0][0].Filter != nil ||
		e.bundles.wrote[0].Sessions[0].Title != "mi llave" || len(res.Preview.Plan.Warnings) != 1 {
		t.Errorf("exportar lo propio cambió: %+v", res.Preview)
	}
}

// Una herramienta que no sabe tapar: se dice y pide la confirmación de
// peligro, que -y no acepta.
func TestExportShareUnchecked(t *testing.T) {
	ctx, tg, req := context.Background(), Target{Tool: domain.ToolClaude}, ExportRequest{Share: true}
	e, _ := shareEnv(false)
	_, err := e.svc.ExportSessions(ctx, tg, req, NewConfirmGate(true, nil, nil))
	var nc *NeedsConfirmation
	if !errors.As(err, &nc) || len(nc.Missing) != 1 || nc.Missing[0].ID != domain.ConfirmExperimental || !nc.Missing[0].Danger ||
		len(e.bundles.wrote) != 0 {
		t.Fatalf("sin --accept: %v", err)
	}
	ws := nc.Preview.(*ExportPreview).Plan.Warnings
	if !warned(ws, domain.WarnShareScrub, "tal cual") || warned(ws, domain.WarnShare, "se tapan") {
		t.Errorf("avisos: %+v", ws)
	}
	e, _ = shareEnv(false)
	if _, err := e.svc.ExportSessions(ctx, tg, req, NewConfirmGate(true, []string{domain.ConfirmExperimental}, nil)); err != nil ||
		len(e.bundles.wrote) != 1 {
		t.Errorf("con --accept: %v", err)
	}
	e, _ = shareEnv(true)
	e.svc.d.Secrets = nil
	if _, err := e.svc.ExportSessions(ctx, tg, req, e.cf); !errors.Is(err, ErrMisconfig) {
		t.Errorf("sin detector: %v", err)
	}
}

// Si el archivo escrito tiene más posibles secretos que la vista previa (el
// agente siguió escribiendo), se avisa.
func TestExportShareRecheck(t *testing.T) {
	e, _ := shareEnv(true)
	e.bundles.view = &fakeView{m: Manifest{Sessions: []domain.Session{{Title: "llave llave"}}}}
	res, err := e.svc.ExportSessions(context.Background(), Target{Tool: domain.ToolClaude}, ExportRequest{Share: true}, e.cf)
	if err != nil || !warned(res.Bundle.Warnings, domain.WarnSecrets, "cambió después") || !e.bundles.view.closed {
		t.Errorf("%v %+v", err, res)
	}
	e, _ = shareEnv(true)
	e.bundles.extractErr = errFake
	res, err = e.svc.ExportSessions(context.Background(), Target{Tool: domain.ToolClaude}, ExportRequest{Share: true}, e.cf)
	if err != nil || !warned(res.Bundle.Warnings, domain.WarnSecrets, "no se pudo") {
		t.Errorf("%v %+v", err, res)
	}
}

// B2: hacia otra persona y hacia un grupo el manifiesto es anónimo; para uno
// mismo, no. B1: también el título en un grupo va sin posibles secretos.
func TestExportAnonymousManifest(t *testing.T) {
	for _, req := range []ExportRequest{{Share: true}, {ForTeam: true}, {}} {
		e, _ := shareEnv(true)
		if _, err := e.svc.ExportSessions(context.Background(), Target{Tool: domain.ToolClaude}, req, e.cf); err != nil {
			t.Fatal(err)
		}
		shared := req.Share || req.ForTeam
		if m := e.bundles.wrote[0]; m.Anonymous != shared || (m.Sessions[0].Title == "mi [tapado]") != shared {
			t.Errorf("%+v: %+v", req, m)
		}
	}
}

// B3: un tipo que sube aunque el total no suba.
type kindsScanner struct {
	fakeScanner
	found [][]domain.SecretCount
}

func (k *kindsScanner) ScanSecrets(context.Context, []ExportEntry) ([]domain.SecretCount, error) {
	out := k.found[0]
	k.found = k.found[1:]
	return out, nil
}

func TestExportShareRecheckByKind(t *testing.T) {
	e, _ := shareEnv(true)
	e.svc.d.Secrets = &kindsScanner{found: [][]domain.SecretCount{{{Kind: "a", Count: 3}}, {{Kind: "a", Count: 1}, {Kind: "b", Count: 1}}}}
	res, err := e.svc.ExportSessions(context.Background(), Target{Tool: domain.ToolClaude}, ExportRequest{Share: true}, e.cf)
	if err != nil || !warned(res.Bundle.Warnings, domain.WarnSecrets, "cambió después") {
		t.Errorf("%v %+v", err, res)
	}
}

// El aviso no promete más de lo que se tapa, y cuenta las líneas quitadas.
func TestShareNotes(t *testing.T) {
	e, _ := shareEnv(true)
	pv := &ExportPreview{ForOther: true, Plan: exportPlan(), Share: &ShareStats{Invalid: 2}}
	ws := e.svc.shareNotes(pv)
	if !warned(ws, domain.WarnShare, "lo que escribas o pegues en el chat") || !warned(ws, domain.WarnShareScrub, "2 líneas ilegibles") {
		t.Errorf("%+v", ws)
	}
}
