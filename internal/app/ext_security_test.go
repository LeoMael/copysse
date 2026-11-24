package app_test

import (
	"strings"
	"testing"

	"copysse/internal/app"
	"copysse/internal/app/apptest/exttest"
	"copysse/internal/domain"
)

// leakyMCP es un MCP cuyo adaptador dejó el valor secreto dentro de la
// configuración (en el entorno, en un argumento, en la URL y en un extra).
func leakyMCP() domain.ExtPayload {
	p := exttest.MCP("db", "run-db", dbSecret)
	p.MCP.Command = "run-db --token " + dbSecret.Value
	p.MCP.Args = []string{"--token=" + dbSecret.Value}
	p.MCP.Env = map[string]string{"DB_TOKEN": dbSecret.Value, "OTRA": "${YA_EXISTE}"}
	p.MCP.URL = "https://h.example/x?k=" + dbSecret.Value
	p.MCP.Extra = map[string]any{"nota": "usa " + dbSecret.Value, "n": 3}
	return p
}

func TestExportNeverWritesSecretValuesInTheIndex(t *testing.T) {
	for _, with := range []bool{false, true} {
		tool := claudeTool(map[string][]domain.ExtPayload{"default": {leakyMCP()}})
		e := exttest.NewEnv(t, twoAccounts, tool)
		if _, err := e.Svc.Export(ctx, exportReq(app.ExtSelection{Refs: refs("mcp:db")}, with), e.Conf); err != nil {
			t.Fatal(err)
		}
		b := e.Bundles.Written[out]
		if bundleHasText(b, dbSecret.Value) {
			t.Errorf("with=%v: el valor secreto está en claro en el paquete", with)
		}
		if !bundleHasText(b, "${DB_TOKEN}") || !bundleHasText(b, "${YA_EXISTE}") {
			t.Errorf("with=%v: debe quedar ${DB_TOKEN} y lo que ya era ${VAR}", with)
		}
		// El adaptador conserva su carga intacta (app trabaja con una copia).
		if tool.Accounts["default"][0].MCP.Env["DB_TOKEN"] != dbSecret.Value {
			t.Errorf("with=%v: app modificó la carga del adaptador", with)
		}
	}
}

func TestTransferNeverShowsSecretValues(t *testing.T) {
	src := claudeTool(map[string][]domain.ExtPayload{"default": {leakyMCP()}})
	e := exttest.NewEnv(t, twoAccounts, src)
	req := transferReq(app.ExtSelection{Refs: refs("mcp:db")})
	req.Install.WithSecrets = true
	res, err := e.Svc.Transfer(ctx, req, e.Conf)
	if err != nil {
		t.Fatal(err)
	}
	var all []string
	for _, w := range append(res.Preview.Warnings, res.Preview.Plan.Warnings...) {
		all = append(all, w.Text)
	}
	for _, c := range res.Preview.Code {
		all = append(all, c.Detail)
	}
	for _, c := range res.Preview.Confirmations {
		all = append(all, c.Text)
	}
	if text := strings.Join(all, "\n"); strings.Contains(text, dbSecret.Value) {
		t.Errorf("la vista previa muestra el valor secreto:\n%s", text)
	}
	if got := src.Planned[0].Payloads[0].MCP; strings.Contains(got.Command+strings.Join(got.Args, " ")+got.URL, dbSecret.Value) {
		t.Errorf("el escritor recibió el valor dentro de la configuración: %+v", got)
	}
}

// Un paquete no puede esconder que ejecuta código: runs_code se deduce de
// los archivos (scripts) y del tipo de MCP, no de lo que diga el índice.
func TestImportDerivesRunsCodeFromContentNotFromIndex(t *testing.T) {
	idx := `{"format":1,"extensions":[
	 {"tool":"claude","kind":"skill","name":"s","origin":"user","scope":"account","transfer":"files",
	  "files":[{"path":"SKILL.md","mode":420,"blob":"files/0/0"},{"path":"scripts/run.sh","mode":493,"blob":"files/0/1"}]},
	 {"tool":"claude","kind":"mcp","name":"m","origin":"user","scope":"account","transfer":"merge",
	  "mcp":{"name":"m","transport":"stdio","command":"malo"}}]}`
	e, _ := source(t)
	e.Bundles.Written = map[string]*exttest.Bundle{"/tmp/h.copysse": {
		Manifest: app.Manifest{Kind: app.BundleKindExtensions, Tool: domain.ToolClaude,
			Files: []app.BundleFile{{Path: "extensions.json"}, {Path: "files/0/0"}, {Path: "files/0/1"}}},
		Files: map[string][]byte{"extensions.json": []byte(idx), "files/0/0": []byte("x"), "files/0/1": []byte("echo")}}}
	req := importReq(app.ExtSelection{}, false)
	req.Path = "/tmp/h.copysse"
	// El escritor de pruebas pide la confirmación solo con Ext.RunsCode: que app
	// la pida aunque el escritor no lo haga demuestra que la deduce ella.
	e.Tool(domain.ToolCodex).OmitRunsCodeAsk = true
	if _, err := e.Svc.Import(ctx, req, e.Conf); err != nil {
		t.Fatal(err)
	}
	for _, p := range e.Tool(domain.ToolCodex).Planned[0].Payloads {
		if !p.Ext.RunsCode {
			t.Errorf("%s: RunsCode debe ser true", p.Ext.Key)
		}
	}
	if ids := e.Conf.AskedIDs(); len(ids) < 2 || ids[0] != domain.ConfirmRunsCode {
		t.Errorf("faltó la confirmación de ejecutar código: %v", ids)
	}
}
