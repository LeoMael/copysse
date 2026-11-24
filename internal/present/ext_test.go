package present

import (
	"errors"
	"strings"
	"testing"
	"time"

	"copysse/internal/app"
	"copysse/internal/domain"
	"copysse/internal/fsplan"
)

const secretValue = "s3cr3t-value-xyz"

func extRow(kind domain.ExtKind, name string, mods ...func(*domain.Extension)) domain.Extension {
	e := domain.Extension{Tool: domain.ToolClaude, Account: "default", Kind: kind, Name: name, Key: domain.ExtKey(kind, name),
		Origin: domain.OriginUser, Scope: domain.ScopeAccount, Transfer: domain.TransferFiles}
	for _, m := range mods {
		m(&e)
	}
	return e
}

func TestExtTableGroupsAndFlags(t *testing.T) {
	l := app.ExtList{Items: []domain.Extension{
		extRow(domain.ExtMCP, "db", func(e *domain.Extension) { e.RunsCode, e.HasSecrets = true, true }),
		extRow(domain.ExtSkill, "beta"),
		extRow(domain.ExtSkill, "alfa"+evil, func(e *domain.Extension) {
			e.Scope, e.Project, e.Origin = domain.ScopeProject, "/home/u/proy", domain.OriginProject
			e.Warnings = []domain.Warning{{Code: domain.WarnLossy, Text: "pierde allowed-tools"}}
		}),
		extRow(domain.ExtSkill, "global", func(e *domain.Extension) { e.Scope = domain.ScopeMachine }),
		extRow(domain.ExtSkill, "nube", func(e *domain.Extension) { e.Origin, e.Transfer = domain.OriginSynced, domain.TransferInfo }),
	}}
	out := ExtTable(l)
	txt := strings.Join(out.Strings(), "\n")
	if strings.Contains(txt, "\x1b") || strings.Contains(txt, "‮") {
		t.Errorf("la tabla lleva caracteres de control: %q", txt)
	}
	for _, want := range []string{"Skills (4)", "Servidores MCP (1)", "NOMBRE", "ORIGEN", "ALCANCE", "ESTADO", "AVISOS",
		"ejecuta código, puede llevar secretos", "proyecto proy", "solo informativa", "de tu cuenta en la nube",
		"Se pierde al traducir: pierde allowed-tools", ExtSharedNote} {
		if !strings.Contains(txt, want) {
			t.Errorf("falta %q en:\n%s", want, txt)
		}
	}
	if strings.Index(txt, "Skills") > strings.Index(txt, "Servidores MCP") {
		t.Error("las skills van antes que los MCP")
	}
	if got := ExtTable(app.ExtList{}).Strings(); len(got) != 1 || got[0] != NoExtensions {
		t.Errorf("vacía = %v", got)
	}
}

func TestExtMatrixRender(t *testing.T) {
	a, b := extRow(domain.ExtSkill, "x"), extRow(domain.ExtSkill, "x")
	m := &app.ExtMatrix{
		Columns: []app.ExtColumn{{Tool: domain.ToolClaude, Account: "default"}, {Tool: domain.ToolClaude, Account: "work"},
			{Tool: domain.ToolAgy, Scope: domain.ScopeMachine}},
		Rows: []app.ExtMatrixRow{
			{Key: "skill:x", Kind: domain.ExtSkill, Name: "x", Origin: domain.OriginUser, Cells: []app.ExtCell{
				{State: app.CellSame, Ext: &a}, {State: app.CellDiffers, Ext: &b}, {State: app.CellMissing}}},
			{Key: "skill:nube", Origin: domain.OriginSynced, Cells: []app.ExtCell{{State: app.CellInfo}, {State: app.CellMissing}, {State: app.CellMissing}}},
		},
		Warnings: []domain.Warning{{Code: domain.WarnMachineScope, Text: "agy comparte todo"}},
	}
	txt := strings.Join(ExtMatrix(m).Strings(), "\n")
	for _, want := range []string{"claude/default", "claude/work", "agy (equipo)", "igual", "distinta", "falta", "info",
		"skill:nube [de tu cuenta en la nube]", ExtMatrixLegend, ExtSharedNote, "Compartido por todas las cuentas: agy comparte todo"} {
		if !strings.Contains(txt, want) {
			t.Errorf("falta %q en:\n%s", want, txt)
		}
	}
	if got := ExtMatrix(&app.ExtMatrix{}).Strings(); got[0] != NoExtensions {
		t.Errorf("vacía = %v", got)
	}
}

func TestExtWarningsKindsAndDefaults(t *testing.T) {
	ws := []domain.Warning{{Code: domain.WarnLossy, Text: "pierde model"}, {Code: domain.WarnSecrets}, {Code: domain.WarnRunsCode, Text: "hook"},
		{Code: domain.WarnInfoOnly}, {Code: domain.WarnMachineScope}, {Code: domain.WarnGeneric, Text: "otro" + evil}}
	out := ExtWarnings(ws)
	want := []struct {
		k    Kind
		text string
	}{{KindWarn, "Se pierde al traducir: pierde model"}, {KindDanger, "Secretos: lleva o puede llevar secretos"},
		{KindDanger, "Ejecuta código: hook"}, {KindWarn, "Solo se muestra: solo se muestra"},
		{KindWarn, "Compartido por todas las cuentas: se instala en el equipo"}, {KindWarn, "Aviso: otro" + san(evil)}}
	if len(out) != len(want) {
		t.Fatalf("líneas = %v", out)
	}
	for i, w := range want {
		if out[i].Kind != w.k || !strings.HasPrefix(out[i].Text, w.text) {
			t.Errorf("aviso %d = %+v, quiero %v %q", i, out[i], w.k, w.text)
		}
	}
}

func extPreview() *app.ExtPreview {
	acc := func(n string) domain.Account {
		return domain.Account{Tool: domain.ToolClaude, Name: n, Home: "/h/" + n}
	}
	plan := &app.ExtInstallPlan{
		Install: fsplan.Plan{Ops: []fsplan.Op{fsplan.Put{Dst: "/h/work/mcp.json", Data: []byte(secretValue)}}},
		Summary: app.ExtInstallSummary{Items: []app.ExtInstallItem{
			{Key: "skill:a", Action: app.ExtInstall, Dest: "/h/work/skills/a"},
			{Key: "skill:b", Action: app.ExtReplace, Dest: "/h/work/skills/b"},
			{Key: "skill:c", Action: app.ExtSame},
			{Key: "skill:d", Action: app.ExtKeep, Reason: "contenido distinto"},
			{Key: "mcp:e", Action: app.ExtUnsupported, Reason: "el destino no admite MCP"},
			{Key: "skill:f", Action: app.ExtInstall, Dest: "/g/f", Scope: domain.ScopeMachine},
		}},
		Warnings:      []domain.Warning{{Code: domain.WarnLossy, Text: "se pierde model"}},
		Confirmations: []domain.Confirmation{{ID: domain.ConfirmRunsCode, Danger: true, Text: "ejecuta código"}},
	}
	return &app.ExtPreview{Action: app.ExtActionTransfer, From: &app.ExtEnd{Tool: domain.ToolClaude, Account: acc("default")},
		To: &app.ExtEnd{Tool: domain.ToolClaude, Account: acc("work")}, Items: []domain.Extension{extRow(domain.ExtSkill, "a")},
		Plan: plan, Code: []app.ExtCodeLine{{Key: "mcp:db", Detail: "npx run ${DB_TOKEN}"}}, SecretNames: []string{"DB_TOKEN"},
		Warnings:      []domain.Warning{{Code: domain.WarnSecrets, Text: "1 variable con secreto"}},
		Confirmations: plan.Confirmations}
}

func TestExtPlanTransfer(t *testing.T) {
	pv := extPreview()
	pv.DryRun = true
	txt := strings.Join(ExtPlan(pv).Strings(), "\n")
	for _, want := range []string{"Pasar extensiones de claude (default)", "a claude (work)",
		"+ skill:a → /h/work/skills/a", "~ skill:b", "(se reemplaza", "= skill:c", "se omite", "! skill:d", "--replace",
		"x mcp:e", "no la admite", "Estas extensiones ejecutan código", "mcp:db: npx run ${DB_TOKEN}",
		"Se pierde al traducir: se pierde model", "Secretos: 1 variable con secreto", "Variables con secreto (solo nombres): DB_TOKEN",
		ExtSharedNote, "Al hacerlo de verdad se te pedirá confirmar antes de escribir."} {
		if !strings.Contains(txt, want) {
			t.Errorf("falta %q en:\n%s", want, txt)
		}
	}
	if strings.Contains(txt, secretValue) {
		t.Error("el plan muestra un valor secreto")
	}
	// Lo que ejecutan las extensiones sale una vez, no también como aviso.
	pv.Plan.Warnings = append(pv.Plan.Warnings, domain.Warning{Code: domain.WarnRunsCode, Text: "lleva scripts"})
	if txt := strings.Join(ExtPlan(pv).Strings(), "\n"); strings.Contains(txt, "Ejecuta código: lleva scripts") {
		t.Errorf("el código que se ejecuta se repite como aviso:\n%s", txt)
	}
	if k, _ := kindOf(ExtPlan(pv), "mcp:db: npx"); k != KindDanger {
		t.Errorf("el código que se ejecuta debe ser peligro: %v", k)
	}
	if !hasLine(PreviewWith(pv, PlanOptions{}), "Pasar extensiones") || ExtPlan(nil) != nil {
		t.Error("PreviewWith no dibuja ExtPreview")
	}
}

func TestExtPlanExportAndImport(t *testing.T) {
	exp := &app.ExtPreview{Action: app.ExtActionExport, From: &app.ExtEnd{Tool: domain.ToolClaude}, Output: "/tmp/e.copysse",
		Encrypted: true, WithSecrets: true, SecretNames: []string{"A"}, Items: []domain.Extension{extRow(domain.ExtSkill, "a")}}
	txt := strings.Join(ExtPlan(exp).Strings(), "\n")
	for _, want := range []string{"Exportar extensiones de claude", "1 extensión → /tmp/e.copysse", "irán cifrados con una frase de paso",
		"se te pedirá la frase de paso después de confirmar"} {
		if !strings.Contains(txt, want) {
			t.Errorf("exportar: falta %q en:\n%s", want, txt)
		}
	}
	m := app.Manifest{Tool: domain.ToolCodex, Source: app.SourceHost{Hostname: "casa", OS: "linux"}, CreatedAt: time.Date(2026, 11, 18, 10, 0, 0, 0, time.UTC)}
	imp := &app.ExtPreview{Action: app.ExtActionImport, Manifest: &m, To: &app.ExtEnd{Tool: domain.ToolClaude, Account: domain.Account{Name: "work"}}}
	txt = strings.Join(ExtPlan(imp).Strings(), "\n")
	if !strings.Contains(txt, "Importar extensiones de casa (linux), codex") || !strings.Contains(txt, "Destino: claude (work)") {
		t.Errorf("importar:\n%s", txt)
	}
}

func TestExtInstallResult(t *testing.T) {
	pv := extPreview()
	pv.WithSecrets = false
	res := &app.ExtTransferResult{Preview: pv, Install: &fsplan.Result{Written: []string{"/h/work/skills/a"}, Conflicts: []string{"/h/work/skills/d"}}}
	txt := strings.Join(ExtInstallResult(res, nil).Strings(), "\n")
	for _, want := range []string{"Listo: 2 instaladas, 1 reemplazada, 1 ya estaba igual, 1 conservada", "1 sin soporte en el destino",
		"NO copiado porque ya existe distinto", "Define estas variables donde las uses (sus valores no se copiaron): DB_TOKEN",
		ExtSharedNote, "Abre una sesión nueva"} {
		if !strings.Contains(txt, want) {
			t.Errorf("falta %q en:\n%s", want, txt)
		}
	}
	if k, _ := kindOf(ExtInstallResult(res, nil), "Listo:"); k != KindOK {
		t.Error("Listo no es OK")
	}
	none := &app.ExtTransferResult{Preview: &app.ExtPreview{Plan: &app.ExtInstallPlan{Summary: app.ExtInstallSummary{
		Items: []app.ExtInstallItem{{Key: "skill:c", Action: app.ExtSame}}}}}}
	if txt := strings.Join(ExtInstallResult(none, nil).Strings(), "\n"); !strings.Contains(txt, "No se instaló nada: 1 ya estaba igual.") {
		t.Errorf("sin cambios:\n%s", txt)
	}
	dry := ExtInstallResult(&app.ExtTransferResult{Preview: pv, DryRun: true, Install: &fsplan.Result{Written: []string{"/x"}}}, nil)
	if !hasLine(dry, "Se escribiría 1 destino") || !hasLine(dry, "--dry-run") {
		t.Errorf("--dry-run: %v", dry.Strings())
	}
}

func TestExtInstallResultFailure(t *testing.T) {
	fail := errors.New("disco lleno")
	if got := ExtInstallResult(nil, fail); len(got) != 1 || got[0].Kind != KindError {
		t.Errorf("sin resultado: %v", got)
	}
	if ExtInstallResult(nil, nil) != nil {
		t.Error("nil sin error")
	}
	half := ExtInstallResult(&app.ExtTransferResult{Install: &fsplan.Result{Written: []string{"/a"}, BackupDir: "/bk"}}, fail)
	for _, want := range []string{"La instalación de extensiones falló a mitad", "ya instalado: /a", "respaldo: /bk", "disco lleno"} {
		if !hasLine(half, want) {
			t.Errorf("falta %q en %v", want, half.Strings())
		}
	}
	if !hasLine(ExtInstallResult(&app.ExtTransferResult{}, fail), "falló antes de escribir nada") {
		t.Error("fallo antes de escribir")
	}
	// ImportFailure sigue diciendo "La importación".
	if !hasLine(partialImport(nil), "La importación falló antes de escribir nada") {
		t.Error("partialImport cambió de texto")
	}
}

func TestExtExportResult(t *testing.T) {
	pv := &app.ExtPreview{Encrypted: true, SecretNames: []string{"A", "B"}}
	r := &app.ExtExportResult{Preview: pv, Bundle: &app.BundleInfo{Path: "/tmp/e x.copysse", Size: 2048}}
	txt := strings.Join(ExtExportResult(r).Strings(), "\n")
	for _, want := range []string{"Listo: /tmp/e x.copysse", "permisos 600", "copysse ext import 'e x.copysse'", "van cifrados", "--with-secrets"} {
		if !strings.Contains(txt, want) {
			t.Errorf("falta %q en:\n%s", want, txt)
		}
	}
	pv.Encrypted = false
	if !hasLine(ExtExportResult(r), "no lleva los valores de A, B") {
		t.Error("sin cifrar con secretos debe avisar de las variables")
	}
	if ExtExportResult(nil) != nil {
		t.Error("nil")
	}
}

func TestFileDetectionExtensions(t *testing.T) {
	m := &app.Manifest{Tool: domain.ToolClaude, Source: app.SourceHost{Hostname: "casa"}, CreatedAt: time.Now()}
	out := FileDetection(&app.FileDetection{Kind: app.FileExtensions, Manifest: m})
	if !hasLine(out, "Paquete de extensiones de claude") || !hasLine(out, "copysse ext import") {
		t.Errorf("detección = %v", out.Strings())
	}
	if !hasLine(FileDetection(&app.FileDetection{Kind: app.FileExtensions}), "Paquete de extensiones.") {
		t.Error("sin manifiesto")
	}
}

func TestExtKeepTextFollowsCause(t *testing.T) {
	cases := []struct {
		name    string
		it      app.ExtInstallItem
		want    []string
		notWant []string
	}{
		{"por defecto", app.ExtInstallItem{Key: "skill:a", Action: app.ExtKeep}, []string{"ya existe y es distinta", "usa --replace"}, nil},
		{"distinta", app.ExtInstallItem{Key: "skill:a", Action: app.ExtKeep, Cause: app.ExtCauseDiffers}, []string{"usa --replace"}, nil},
		{"repite la frase", app.ExtInstallItem{Key: "skill:a", Action: app.ExtKeep, Reason: "ya existe una distinta en /x; se conserva"},
			[]string{"usa --replace"}, []string{"/x"}},
		{"enlace", app.ExtInstallItem{Key: "skill:a", Action: app.ExtKeep, Cause: app.ExtCauseLink, Reason: "/h/skills/a"},
			[]string{"enlace simbólico", "/h/skills/a"}, []string{"usa --replace", "ya existe y es distinta"}},
		{"bloqueado", app.ExtInstallItem{Key: "skill:a", Action: app.ExtKeep, Cause: app.ExtCauseBlocked},
			[]string{"no se puede leer o escribir"}, []string{"usa --replace"}},
		{"lote", app.ExtInstallItem{Key: "skill:a", Action: app.ExtKeep, Cause: app.ExtCauseBatch},
			[]string{"otra extensión del mismo lote"}, []string{"usa --replace"}},
	}
	for _, c := range cases {
		line := extActionLine(c.it)
		if line.Kind != KindWarn {
			t.Errorf("%s: kind = %v", c.name, line.Kind)
		}
		for _, w := range c.want {
			if !strings.Contains(line.Text, w) {
				t.Errorf("%s: falta %q en %q", c.name, w, line.Text)
			}
		}
		for _, w := range c.notWant {
			if strings.Contains(line.Text, w) {
				t.Errorf("%s: sobra %q en %q", c.name, w, line.Text)
			}
		}
	}
}

func TestExtDryRunNoteOnlyWhenWriting(t *testing.T) {
	const note = "Al hacerlo de verdad se te pedirá confirmar"
	pv := extPreview()
	pv.DryRun = true
	if txt := strings.Join(ExtPlan(pv).Strings(), "\n"); !strings.Contains(txt, note) {
		t.Errorf("con operaciones falta el aviso:\n%s", txt)
	}
	pv.Plan.Install.Ops = nil
	if txt := strings.Join(ExtPlan(pv).Strings(), "\n"); strings.Contains(txt, note) {
		t.Errorf("sin operaciones no se preguntará nada:\n%s", txt)
	}
	pv.Plan = nil
	if txt := strings.Join(ExtPlan(pv).Strings(), "\n"); strings.Contains(txt, note) {
		t.Errorf("sin plan no se preguntará nada:\n%s", txt)
	}
}
