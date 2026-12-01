package app_test

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"

	"copysse/internal/app"
	"copysse/internal/app/apptest/exttest"
	"copysse/internal/domain"
)

const out = "/tmp/ext.copysse"

var dbSecret = domain.SecretRef{Name: "DB_TOKEN", Value: "s3cr3t-value"}

func exportReq(sel app.ExtSelection, with bool) app.ExtExportRequest {
	return app.ExtExportRequest{From: app.Target{Tool: domain.ToolClaude}, Select: sel, WithSecrets: with, Output: out}
}

func bundleHasText(b *exttest.Bundle, s string) bool {
	for _, data := range b.Files {
		if bytes.Contains(data, []byte(s)) {
			return true
		}
	}
	return false
}

func source(t *testing.T) (*exttest.Env, *exttest.Tool) {
	skill := exttest.Skill("uno", "contenido uno")
	skill.Files = append(skill.Files, domain.PayloadFile{Path: "scripts/run.sh", Mode: 0o755, Data: []byte("echo hi")})
	tool := claudeTool(map[string][]domain.ExtPayload{"default": {skill, exttest.MCP("db", "run-db", dbSecret), exttest.Skill("dos", "dos")}})
	return exttest.NewEnv(t, twoAccounts, tool, exttest.New(domain.ToolCodex)), tool
}

func TestExportWithoutSecretsLeavesThemOut(t *testing.T) {
	e, _ := source(t)
	res, err := e.Svc.Export(ctx, exportReq(app.ExtSelection{Kinds: []domain.ExtKind{domain.ExtSkill, domain.ExtMCP}}, false), e.Conf)
	if err != nil {
		t.Fatal(err)
	}
	b := e.Bundles.Written[out]
	if b == nil || !b.Manifest.IsExtensions() || b.Manifest.Tool != domain.ToolClaude || b.Manifest.ToolVersion != "1.0" {
		t.Fatalf("paquete = %+v", b)
	}
	if _, ok := b.Files["secrets.age"]; ok || bundleHasText(b, dbSecret.Value) {
		t.Error("el paquete sin --with-secrets lleva el secreto")
	}
	if !bundleHasText(b, "DB_TOKEN") {
		t.Error("el índice debe anotar el nombre de la variable")
	}
	if len(e.Vault.Sealed) != 0 || res.Preview.Encrypted || e.Scratch.Cleaned != 0 {
		t.Errorf("no debía cifrar nada: %+v", res.Preview)
	}
	if got := e.Conf.AskedIDs(); len(got) != 1 || got[0] != domain.ConfirmCreate {
		t.Errorf("preguntas = %v", got)
	}
	var warned bool
	for _, w := range res.Preview.Warnings {
		warned = warned || w.Code == domain.WarnSecrets && strings.Contains(w.Text, "DB_TOKEN") && !strings.Contains(w.Text, dbSecret.Value)
	}
	if !warned {
		t.Errorf("faltó el aviso de las variables a definir: %+v", res.Preview.Warnings)
	}
}

func TestExportWithSecretsSealsThem(t *testing.T) {
	e, _ := source(t)
	res, err := e.Svc.Export(ctx, exportReq(app.ExtSelection{Refs: refs("mcp:db", "skill:uno")}, true), e.Conf)
	if err != nil {
		t.Fatal(err)
	}
	b := e.Bundles.Written[out]
	if _, ok := b.Files["secrets.age"]; !ok {
		t.Fatal("el paquete con --with-secrets debe llevar secrets.age")
	}
	if bundleHasText(b, dbSecret.Value) {
		t.Error("el valor secreto está en claro dentro del paquete")
	}
	if len(e.Vault.Sealed) != 1 || !strings.Contains(e.Vault.Sealed[0].Data, dbSecret.Value) {
		t.Errorf("el valor debe ir a la bóveda: %+v", e.Vault.Sealed)
	}
	if !res.Preview.Encrypted || e.Scratch.Cleaned != 1 {
		t.Errorf("cifrado %v, carpetas temporales borradas %d", res.Preview.Encrypted, e.Scratch.Cleaned)
	}
	if got := e.Conf.AskedIDs(); len(got) != 2 || got[0] != domain.ConfirmWithSecrets || got[1] != domain.ConfirmCreate {
		t.Errorf("preguntas = %v", got)
	}
	if len(res.Preview.Code) != 2 || strings.Contains(fmt.Sprint(res.Preview.Code), dbSecret.Value) {
		t.Errorf("la línea de código no debe llevar secretos: %+v", res.Preview.Code)
	}
}

// Una salida que ya existe termina con un solo error, sin plan ni preguntas.
func TestExportOutputExistsAndDenied(t *testing.T) {
	e, _ := source(t)
	e.Bundles.Existing = map[string]bool{out: true}
	_, err := e.Svc.Export(ctx, exportReq(app.ExtSelection{Refs: refs("skill:uno")}, false), e.Conf)
	if err == nil || !strings.Contains(err.Error(), "ya existe") || len(e.Conf.Asked) != 0 || len(e.Conf.Reviewed) != 0 {
		t.Errorf("salida existente: %v (preguntas %v)", err, e.Conf.AskedIDs())
	}
	e.Bundles.Existing = nil
	e.Conf.DenyAll = true
	if _, err = e.Svc.Export(ctx, exportReq(app.ExtSelection{Refs: refs("skill:uno")}, false), e.Conf); !errors.Is(err, app.ErrCanceled) || len(e.Bundles.Written) != 0 {
		t.Errorf("rechazado: %v", err)
	}
	e.Conf.DenyAll = false
	e.Vault.UnsealErr = nil
	req := exportReq(app.ExtSelection{Refs: refs("skill:uno")}, false)
	req.Output = ""
	res, err := e.Svc.Export(ctx, req, e.Conf)
	if err != nil || !strings.HasPrefix(res.Preview.Output, "extensiones-claude-") {
		t.Errorf("nombre por defecto: %v %+v", err, res)
	}
}

func TestExportWithSecretsFlagWithoutSecretsDoesNotEncrypt(t *testing.T) {
	e, _ := source(t)
	res, err := e.Svc.Export(ctx, exportReq(app.ExtSelection{Refs: refs("skill:uno")}, true), e.Conf)
	if err != nil || res.Preview.Encrypted || len(e.Vault.Sealed) != 0 {
		t.Fatalf("%+v %v", res, err)
	}
	if len(res.Preview.Warnings) == 0 {
		t.Error("debe avisar de que no había secretos que cifrar")
	}
}

func importReq(sel app.ExtSelection, with bool) app.ExtImportRequest {
	return app.ExtImportRequest{Path: out, To: app.Target{Tool: domain.ToolCodex, Account: "work"}, Select: sel,
		Install: app.ExtInstallRequest{WithSecrets: with}}
}

func TestImportRoundTripAcrossTools(t *testing.T) {
	e, _ := source(t)
	if _, err := e.Svc.Export(ctx, exportReq(app.ExtSelection{Refs: refs("skill:uno", "mcp:db")}, false), e.Conf); err != nil {
		t.Fatal(err)
	}
	dst := e.Tool(domain.ToolCodex)
	e.Conf.Asked = nil
	res, err := e.Svc.Import(ctx, importReq(app.ExtSelection{}, false), e.Conf)
	if err != nil {
		t.Fatal(err)
	}
	got := dst.Planned[0].Payloads
	if len(got) != 2 {
		t.Fatalf("el escritor recibió %d cargas", len(got))
	}
	skill := got[0]
	if skill.Ext.Key != "skill:uno" || len(skill.Files) != 2 || string(skill.Files[0].Data) != "contenido uno" {
		t.Errorf("skill = %+v", skill)
	}
	if !skill.Files[1].Executable() || skill.Files[1].Path != "scripts/run.sh" {
		t.Errorf("se perdió el bit de ejecución: %+v", skill.Files)
	}
	if got[1].MCP == nil || got[1].MCP.Command != "run-db" || len(got[1].Secrets) != 0 {
		t.Errorf("mcp = %+v", got[1])
	}
	if res.Preview.Action != app.ExtActionImport || res.Preview.Manifest == nil || res.Preview.To.Account.Name != "work" {
		t.Errorf("vista = %+v", res.Preview)
	}
	ids := e.Conf.AskedIDs()
	if len(ids) != 2 || ids[0] != domain.ConfirmRunsCode || ids[1] != domain.ConfirmApply {
		t.Errorf("preguntas = %v", ids)
	}
	if len(e.Vault.Unsealed) != 0 {
		t.Error("sin --with-secrets no se descifra nada")
	}
}

func TestImportWithSecretsUnseals(t *testing.T) {
	e, _ := source(t)
	if _, err := e.Svc.Export(ctx, exportReq(app.ExtSelection{Refs: refs("mcp:db")}, true), e.Conf); err != nil {
		t.Fatal(err)
	}
	dst := e.Tool(domain.ToolCodex)
	res, err := e.Svc.Import(ctx, importReq(app.ExtSelection{Kinds: []domain.ExtKind{domain.ExtMCP}}, true), e.Conf)
	if err != nil {
		t.Fatal(err)
	}
	// Se planifica dos veces: con valores de relleno (lo que se muestra) y,
	// tras confirmar, con los reales.
	if len(dst.Planned) != 2 {
		t.Errorf("planes = %d", len(dst.Planned))
	}
	last := dst.Planned[len(dst.Planned)-1].Payloads[0].Secrets
	if len(last) != 1 || last[0].Value != dbSecret.Value {
		t.Errorf("secretos al escritor = %+v", last)
	}
	if len(e.Vault.Unsealed) != 1 || !strings.HasSuffix(e.Vault.Unsealed[0], "secrets.age") || !res.Preview.WithSecrets {
		t.Errorf("descifrado: %v %+v", e.Vault.Unsealed, res.Preview)
	}
	var asked bool
	for _, id := range e.Conf.AskedIDs() {
		asked = asked || id == domain.ConfirmWithSecrets
	}
	if !asked {
		t.Errorf("faltó confirmar los valores secretos: %v", e.Conf.AskedIDs())
	}
	// Sin la frase de paso correcta no se instala nada.
	e.Vault.UnsealErr = errors.New("frase de paso incorrecta")
	nPlans := len(e.FS.Plans)
	if _, err := e.Svc.Import(ctx, importReq(app.ExtSelection{}, true), e.Conf); !errors.Is(err, e.Vault.UnsealErr) || len(e.FS.Plans) != nPlans {
		t.Errorf("frase incorrecta: %v", err)
	}
}

// orderConf anota cuántas frases de paso se habían pedido cuando se mostró el
// plan y cuando se hizo cada pregunta.
type orderConf struct {
	*exttest.Confirmer
	vault *exttest.Vault
	seen  []string
}

func (o *orderConf) Review(ctx context.Context, p app.Preview) error {
	o.seen = append(o.seen, fmt.Sprintf("plan:%d", len(o.vault.Unsealed)))
	return o.Confirmer.Review(ctx, p)
}

func (o *orderConf) Confirm(ctx context.Context, q domain.Confirmation) (bool, error) {
	o.seen = append(o.seen, fmt.Sprintf("%s:%d", q.ID, len(o.vault.Unsealed)))
	return o.Confirmer.Confirm(ctx, q)
}

// La frase de paso se pide después de mostrar el plan y confirmar: si el
// usuario cancela (o es --dry-run), nunca se pide. El plan que se muestra ya
// trae los nombres de las variables.
func TestImportWithSecretsAsksPassphraseAfterConfirming(t *testing.T) {
	e, _ := source(t)
	if _, err := e.Svc.Export(ctx, exportReq(app.ExtSelection{Refs: refs("mcp:db")}, true), e.Conf); err != nil {
		t.Fatal(err)
	}
	e.Vault.Unsealed = nil
	oc := &orderConf{Confirmer: e.Conf, vault: e.Vault}

	e.Conf.DenyAll = true
	if _, err := e.Svc.Import(ctx, importReq(app.ExtSelection{}, true), oc); !errors.Is(err, app.ErrCanceled) {
		t.Fatalf("cancelar: %v", err)
	}
	if len(e.Vault.Unsealed) != 0 {
		t.Fatalf("se pidió la frase de paso aunque se canceló: %v", e.Vault.Unsealed)
	}
	pv, _ := e.Conf.Reviewed[len(e.Conf.Reviewed)-1].(*app.ExtPreview)
	if pv == nil || len(pv.SecretNames) != 1 || pv.SecretNames[0] != "DB_TOKEN" || !pv.WithSecrets || !pv.Encrypted {
		t.Errorf("el plan debe traer los nombres sin descifrar: %+v", pv)
	}

	req := importReq(app.ExtSelection{}, true)
	req.DryRun = true
	if _, err := e.Svc.Import(ctx, req, oc); err != nil || len(e.Vault.Unsealed) != 0 {
		t.Fatalf("--dry-run no debe pedir la frase: %v %v", err, e.Vault.Unsealed)
	}

	e.Conf.DenyAll, oc.seen = false, nil
	if _, err := e.Svc.Import(ctx, importReq(app.ExtSelection{}, true), oc); err != nil {
		t.Fatal(err)
	}
	if len(e.Vault.Unsealed) != 1 {
		t.Fatalf("debía pedirla una vez: %v", e.Vault.Unsealed)
	}
	for _, step := range oc.seen {
		if !strings.HasSuffix(step, ":0") {
			t.Errorf("la frase se pidió antes de confirmar: %v", oc.seen)
		}
	}
}

func TestImportWithSecretsOnBundleWithoutThem(t *testing.T) {
	e, _ := source(t)
	if _, err := e.Svc.Export(ctx, exportReq(app.ExtSelection{Refs: refs("mcp:db")}, false), e.Conf); err != nil {
		t.Fatal(err)
	}
	res, err := e.Svc.Import(ctx, importReq(app.ExtSelection{}, true), e.Conf)
	if err != nil {
		t.Fatal(err)
	}
	if res.Preview.WithSecrets || len(e.Vault.Unsealed) != 0 {
		t.Errorf("no hay valores que descifrar: %+v", res.Preview)
	}
	var warned bool
	for _, w := range res.Preview.Warnings {
		warned = warned || strings.Contains(w.Text, "sin valores secretos")
	}
	if !warned {
		t.Errorf("faltó el aviso: %+v", res.Preview.Warnings)
	}
}

func TestImportSelectionDryRunAndErrors(t *testing.T) {
	e, _ := source(t)
	if _, err := e.Svc.Export(ctx, exportReq(app.ExtSelection{Refs: refs("skill:uno", "skill:dos")}, false), e.Conf); err != nil {
		t.Fatal(err)
	}
	req := importReq(app.ExtSelection{Refs: refs("skill:dos")}, false)
	req.DryRun = true
	res, err := e.Svc.Import(ctx, req, e.Conf)
	if err != nil || len(res.Preview.Items) != 1 || res.Preview.Items[0].Key != "skill:dos" || !e.FS.Opts[0].DryRun {
		t.Fatalf("selección y --dry-run: %+v %v", res, err)
	}
	if _, err := e.Svc.Import(ctx, importReq(app.ExtSelection{Refs: refs("skill:fantasma")}, false), e.Conf); !errors.Is(err, app.ErrExtNotFound) ||
		!strings.Contains(err.Error(), "el paquete no trae skill:fantasma") {
		t.Errorf("una referencia que el paquete no trae debe ser ErrExtNotFound: %v", err)
	}
	// Solo la cuenta: la herramienta es la del paquete (claude).
	only := importReq(app.ExtSelection{}, false)
	only.To = app.Target{Account: "work"}
	only.DryRun = true
	if res, err := e.Svc.Import(ctx, only, e.Conf); err != nil || res.Preview.To.Tool != domain.ToolClaude || res.Preview.To.Account.Name != "work" {
		t.Errorf("destino solo con la cuenta: %+v %v", res, err)
	}
	if _, err := e.Svc.Import(ctx, importReq(app.ExtSelection{Kinds: []domain.ExtKind{domain.ExtAgent}}, false), e.Conf); !errors.Is(err, app.ErrNoExtensions) {
		t.Errorf("tipo ausente: %v", err)
	}
	bad := importReq(app.ExtSelection{}, false)
	bad.Path = "/tmp/no-existe"
	if _, err := e.Svc.Import(ctx, bad, e.Conf); err == nil {
		t.Error("paquete inexistente")
	}
	if _, err := e.Svc.Import(ctx, importReq(app.ExtSelection{}, false), nil); !errors.Is(err, app.ErrMisconfig) {
		t.Errorf("sin Confirmer: %v", err)
	}
	e.Conf.DenyAll = true
	n := len(e.FS.Plans)
	if _, err := e.Svc.Import(ctx, importReq(app.ExtSelection{}, false), e.Conf); !errors.Is(err, app.ErrCanceled) || len(e.FS.Plans) != n {
		t.Errorf("cancelar: %v", err)
	}
}

func TestImportDefaultsToolToBundleToolAndRejectsConversations(t *testing.T) {
	e, _ := source(t)
	if _, err := e.Svc.Export(ctx, exportReq(app.ExtSelection{Refs: refs("skill:uno")}, false), e.Conf); err != nil {
		t.Fatal(err)
	}
	req := importReq(app.ExtSelection{}, false)
	req.To = app.Target{Account: "work"}
	res, err := e.Svc.Import(ctx, req, e.Conf)
	if err != nil || res.Preview.To.Tool != domain.ToolClaude {
		t.Errorf("herramienta por defecto: %+v %v", res, err)
	}
	e.Bundles.Written["/tmp/conv.copysse"] = &exttest.Bundle{Manifest: app.Manifest{Tool: domain.ToolClaude}}
	req.Path = "/tmp/conv.copysse"
	if _, err := e.Svc.Import(ctx, req, e.Conf); err == nil || !strings.Contains(err.Error(), "conversaciones") {
		t.Errorf("paquete de conversaciones: %v", err)
	}
}

func TestImportRejectsHostileIndexes(t *testing.T) {
	cases := map[string]string{
		"ruta que sale": `{"format":1,"extensions":[{"tool":"claude","kind":"skill","name":"x","origin":"user","scope":"account","transfer":"files",
			"files":[{"path":"../evil","mode":420,"blob":"files/0/0"}]}]}`,
		"blob no listado": `{"format":1,"extensions":[{"tool":"claude","kind":"skill","name":"x","origin":"user","scope":"account","transfer":"files",
			"files":[{"path":"SKILL.md","mode":420,"blob":"files/9/9"}]}]}`,
		"tipo raro":             `{"format":1,"extensions":[{"tool":"claude","kind":"galleta","name":"x","origin":"user","scope":"account","transfer":"files"}]}`,
		"mcp sin configuración": `{"format":1,"extensions":[{"tool":"claude","kind":"mcp","name":"x","origin":"user","scope":"account","transfer":"merge"}]}`,
		"formato futuro":        `{"format":7,"extensions":[]}`,
		"json roto":             `{`,
	}
	e, _ := source(t)
	e.Bundles.Written = map[string]*exttest.Bundle{}
	for name, idx := range cases {
		files := map[string][]byte{"extensions.json": []byte(idx), "files/0/0": []byte("x")}
		m := app.Manifest{Kind: app.BundleKindExtensions, Tool: domain.ToolClaude,
			Files: []app.BundleFile{{Path: "extensions.json"}, {Path: "files/0/0"}}}
		e.Bundles.Written["/tmp/h.copysse"] = &exttest.Bundle{Manifest: m, Files: files}
		req := importReq(app.ExtSelection{}, false)
		req.Path = "/tmp/h.copysse"
		if _, err := e.Svc.Import(ctx, req, e.Conf); err == nil {
			t.Errorf("%s: se aceptó un índice hostil", name)
		}
	}
	if len(e.FS.Plans) != 0 {
		t.Errorf("un índice hostil llegó a instalar (%d planes)", len(e.FS.Plans))
	}
}
