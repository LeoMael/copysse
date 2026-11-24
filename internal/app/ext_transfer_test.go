package app_test

import (
	"context"
	"errors"
	"strings"
	"testing"

	"copysse/internal/app"
	"copysse/internal/app/apptest/exttest"
	"copysse/internal/domain"
)

func refs(keys ...string) []domain.ExtRef {
	var out []domain.ExtRef
	for _, k := range keys {
		kind, name, _ := strings.Cut(k, ":")
		out = append(out, domain.ExtRef{Kind: domain.ExtKind(kind), Name: name})
	}
	return out
}

func transferReq(sel app.ExtSelection) app.ExtTransferRequest {
	return app.ExtTransferRequest{From: app.Target{Tool: domain.ToolClaude}, To: app.Target{Tool: domain.ToolClaude, Account: "work"}, Select: sel}
}

// pair es Claude con dos skills en la principal y una de ellas ya en work.
func pair(t *testing.T) (*exttest.Env, *exttest.Tool) {
	tool := claudeTool(map[string][]domain.ExtPayload{
		"default": {exttest.Skill("uno", "1"), exttest.Skill("dos", "2"), exttest.MCP("db", "run-db")},
		"work":    {},
	})
	return exttest.NewEnv(t, twoAccounts, tool), tool
}

func TestTransferInstallsAndConfirms(t *testing.T) {
	e, tool := pair(t)
	res, err := e.Svc.Transfer(ctx, transferReq(app.ExtSelection{Refs: refs("skill:uno", "skill:dos")}), e.Conf)
	if err != nil {
		t.Fatal(err)
	}
	if len(e.FS.Plans) != 1 || len(e.FS.Plans[0].Ops) != 2 || e.FS.Opts[0].DryRun {
		t.Fatalf("instalación: %d planes, opts %+v", len(e.FS.Plans), e.FS.Opts)
	}
	if e.FS.Cancelable[0] {
		t.Error("la instalación no debe poder cancelarse (context.WithoutCancel)")
	}
	if got := e.Conf.AskedIDs(); len(got) != 1 || got[0] != domain.ConfirmApply {
		t.Errorf("preguntas = %v", got)
	}
	if len(e.Conf.Reviewed) != 1 || e.Conf.Reviewed[0] != res.Preview {
		t.Error("el plan no se mostró al Reviewer")
	}
	if res.Install == nil || res.DryRun || len(res.Preview.Items) != 2 || res.Preview.To.Account.Name != "work" {
		t.Errorf("resultado = %+v", res)
	}
	if got := tool.Planned[0].Account.Name; got != "work" {
		t.Errorf("se planificó en %q, no en work", got)
	}
}

func TestTransferByKindTakesAllCopiable(t *testing.T) {
	info := exttest.Skill("nube", "n")
	info.Ext.Origin, info.Ext.Transfer = domain.OriginSynced, domain.TransferInfo
	proj := exttest.Skill("proy", "p")
	proj.Ext.Scope, proj.Ext.Origin, proj.Ext.Project = domain.ScopeProject, domain.OriginProject, "/p"
	tool := claudeTool(map[string][]domain.ExtPayload{"default": {exttest.Skill("a", "a"), exttest.Skill("b", "b"), info, proj, exttest.MCP("m", "x")}})
	e := exttest.NewEnv(t, twoAccounts, tool)
	res, err := e.Svc.Transfer(ctx, transferReq(app.ExtSelection{Kinds: []domain.ExtKind{domain.ExtSkill}}), e.Conf)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Preview.Items) != 2 {
		t.Errorf("elegidas = %d, quiero solo las 2 skills del usuario", len(res.Preview.Items))
	}
	_, err = e.Svc.Transfer(ctx, transferReq(app.ExtSelection{Kinds: []domain.ExtKind{domain.ExtAgent}}), e.Conf)
	if !errors.Is(err, app.ErrNoExtensions) {
		t.Errorf("tipo sin extensiones: %v", err)
	}
}

func TestTransferDryRunWritesNothing(t *testing.T) {
	e, _ := pair(t)
	req := transferReq(app.ExtSelection{Refs: refs("skill:uno")})
	req.DryRun = true
	res, err := e.Svc.Transfer(ctx, req, e.Conf)
	if err != nil {
		t.Fatal(err)
	}
	if !res.DryRun || len(e.FS.Opts) != 1 || !e.FS.Opts[0].DryRun {
		t.Errorf("--dry-run: res %+v, opts %+v", res, e.FS.Opts)
	}
	if len(e.Conf.Asked) != 0 {
		t.Errorf("--dry-run no pregunta: %v", e.Conf.AskedIDs())
	}
	if len(e.Conf.Reviewed) != 1 {
		t.Error("--dry-run sí muestra el plan")
	}
}

func TestTransferKeepsDifferentAndSkipsSame(t *testing.T) {
	tool := claudeTool(map[string][]domain.ExtPayload{
		"default": {exttest.Skill("igual", "x"), exttest.Skill("distinta", "nueva")},
		"work":    {exttest.Skill("igual", "x"), exttest.Skill("distinta", "vieja")},
	})
	e := exttest.NewEnv(t, twoAccounts, tool)
	res, err := e.Svc.Transfer(ctx, transferReq(app.ExtSelection{Refs: refs("skill:igual", "skill:distinta")}), e.Conf)
	if err != nil {
		t.Fatal(err)
	}
	acts := map[string]app.ExtInstallAction{}
	for _, it := range res.Preview.Plan.Summary.Items {
		acts[it.Key] = it.Action
	}
	if acts["skill:igual"] != app.ExtSame || acts["skill:distinta"] != app.ExtKeep {
		t.Errorf("acciones = %v", acts)
	}
	if len(e.FS.Plans) != 0 || len(e.Conf.Asked) != 0 || res.Install != nil {
		t.Errorf("sin nada que escribir no se instala ni se pregunta (planes %d, preguntas %v)", len(e.FS.Plans), e.Conf.AskedIDs())
	}
	// Con Replace sí se reemplaza lo distinto.
	req := transferReq(app.ExtSelection{Refs: refs("skill:distinta")})
	req.Install.Replace = true
	res, err = e.Svc.Transfer(ctx, req, e.Conf)
	if err != nil || res.Preview.Plan.Summary.Items[0].Action != app.ExtReplace || len(e.FS.Plans) != 1 {
		t.Errorf("--replace: %+v %v", res, err)
	}
}

// Lo que ya está igual en el destino no se instala: no se avisa de su código.
func TestTransferCodeOnlyOfWhatIsInstalled(t *testing.T) {
	run := func(name, data string) domain.ExtPayload {
		p := exttest.Skill(name, data)
		p.Ext.RunsCode = true
		p.Files = append(p.Files, domain.PayloadFile{Path: "scripts/run.sh", Mode: 0o755, Data: []byte("echo " + name)})
		return p
	}
	tool := claudeTool(map[string][]domain.ExtPayload{
		"default": {run("igual", "x"), run("nueva", "n")},
		"work":    {run("igual", "x")},
	})
	e := exttest.NewEnv(t, twoAccounts, tool)
	res, err := e.Svc.Transfer(ctx, transferReq(app.ExtSelection{Refs: refs("skill:igual", "skill:nueva")}), e.Conf)
	if err != nil {
		t.Fatal(err)
	}
	if code := res.Preview.Code; len(code) != 1 || code[0].Key != "skill:nueva" {
		t.Errorf("código = %+v", code)
	}
}

func TestTransferUnsupportedByDestination(t *testing.T) {
	src := claudeTool(map[string][]domain.ExtPayload{"default": {exttest.Skill("a", "a"), exttest.MCP("m", "x")}})
	dst := exttest.New(domain.ToolCodex)
	dst.Unsupported = map[domain.ExtKind]bool{domain.ExtMCP: true}
	e := exttest.NewEnv(t, twoAccounts, src, dst)
	req := app.ExtTransferRequest{From: app.Target{Tool: domain.ToolClaude}, To: app.Target{Tool: domain.ToolCodex},
		Select: app.ExtSelection{Refs: refs("skill:a", "mcp:m")}}
	res, err := e.Svc.Transfer(ctx, req, e.Conf)
	if err != nil {
		t.Fatal(err)
	}
	var unsupported int
	for _, it := range res.Preview.Plan.Summary.Items {
		if it.Action == app.ExtUnsupported && it.Reason != "" {
			unsupported++
		}
	}
	if unsupported != 1 || len(e.FS.Plans[0].Ops) != 1 {
		t.Errorf("sin soporte: %d, ops %d", unsupported, len(e.FS.Plans[0].Ops))
	}
	for _, id := range e.Conf.AskedIDs() {
		if id == domain.ConfirmRunsCode {
			t.Error("el MCP que no se instala no debe pedir confirmación de ejecutar código")
		}
	}
}

func TestTransferCancelWritesNothing(t *testing.T) {
	e, _ := pair(t)
	e.Conf.DenyAll = true
	_, err := e.Svc.Transfer(ctx, transferReq(app.ExtSelection{Refs: refs("skill:uno")}), e.Conf)
	if !errors.Is(err, app.ErrCanceled) || len(e.FS.Plans) != 0 {
		t.Errorf("cancelar: %v, planes %d", err, len(e.FS.Plans))
	}
	cctx, cancel := context.WithCancel(ctx)
	cancel()
	e.Conf.DenyAll = false
	if _, err := e.Svc.Transfer(cctx, transferReq(app.ExtSelection{Refs: refs("skill:uno")}), e.Conf); err == nil || len(e.FS.Plans) != 0 {
		t.Errorf("contexto cancelado: %v, planes %d", err, len(e.FS.Plans))
	}
}

func TestTransferRunsCodeNeedsConfirmation(t *testing.T) {
	for _, omit := range []bool{false, true} {
		e, tool := pair(t)
		tool.OmitRunsCodeAsk = omit // un escritor que olvida pedirla: app la pide igual
		res, err := e.Svc.Transfer(ctx, transferReq(app.ExtSelection{Refs: refs("mcp:db")}), e.Conf)
		if err != nil {
			t.Fatal(err)
		}
		ids := e.Conf.AskedIDs()
		if len(ids) != 2 || ids[0] != domain.ConfirmRunsCode || ids[1] != domain.ConfirmApply {
			t.Errorf("omit=%v preguntas = %v", omit, ids)
		}
		if len(res.Preview.Code) != 1 || !strings.Contains(res.Preview.Code[0].Detail, "run-db") {
			t.Errorf("la vista previa debe mostrar el comando: %+v", res.Preview.Code)
		}
		e.Conf.DenyAll = true
		_, err = e.Svc.Transfer(ctx, transferReq(app.ExtSelection{Refs: refs("mcp:db")}), e.Conf)
		if !errors.Is(err, app.ErrCanceled) || len(e.FS.Plans) != 1 {
			t.Errorf("rechazar ejecutar código debe cancelar: %v, planes %d", err, len(e.FS.Plans))
		}
	}
}

func TestTransferErrors(t *testing.T) {
	e, tool := pair(t)
	same := app.ExtTransferRequest{From: app.Target{Tool: domain.ToolClaude}, To: app.Target{Tool: domain.ToolClaude},
		Select: app.ExtSelection{Refs: refs("skill:uno")}}
	if _, err := e.Svc.Transfer(ctx, same, e.Conf); err == nil || !strings.Contains(err.Error(), "misma cuenta") {
		t.Errorf("misma cuenta: %v", err)
	}
	cases := map[string]app.ExtSelection{
		"no encuentro":        {Refs: refs("skill:fantasma")},
		"indica qué":          {},
		"por nombre o por":    {Refs: refs("skill:uno"), Kinds: []domain.ExtKind{domain.ExtSkill}},
		"tipo de extensión":   {Kinds: []domain.ExtKind{"raro"}},
		"extensión no válida": {Refs: []domain.ExtRef{{Kind: domain.ExtSkill}}},
	}
	for want, sel := range cases {
		_, err := e.Svc.Transfer(ctx, transferReq(sel), e.Conf)
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("selección %q: %v", want, err)
		}
		if notFound := want == "no encuentro"; errors.Is(err, app.ErrExtNotFound) != notFound {
			t.Errorf("selección %q: ErrExtNotFound = %v", want, !notFound)
		}
	}
	if _, err := e.Svc.Transfer(ctx, transferReq(app.ExtSelection{Refs: refs("skill:uno")}), nil); !errors.Is(err, app.ErrMisconfig) {
		t.Errorf("sin Confirmer: %v", err)
	}
	tool.PlanErr = errors.New("plan roto")
	if _, err := e.Svc.Transfer(ctx, transferReq(app.ExtSelection{Refs: refs("skill:uno")}), e.Conf); !errors.Is(err, tool.PlanErr) {
		t.Errorf("error del escritor: %v", err)
	}
	tool.PlanErr = nil
	tool.ReadErr = errors.New("lectura rota")
	if _, err := e.Svc.Transfer(ctx, transferReq(app.ExtSelection{Refs: refs("skill:uno")}), e.Conf); !errors.Is(err, tool.ReadErr) {
		t.Errorf("error del lector: %v", err)
	}
}

func TestTransferRejectsInfoAndProjectRefs(t *testing.T) {
	info := exttest.Skill("nube", "n")
	info.Ext.Origin, info.Ext.Transfer = domain.OriginSynced, domain.TransferInfo
	proj := exttest.Skill("proy", "p")
	proj.Ext.Scope, proj.Ext.Origin, proj.Ext.Project = domain.ScopeProject, domain.OriginProject, "/p"
	e := exttest.NewEnv(t, twoAccounts, claudeTool(map[string][]domain.ExtPayload{"default": {info, proj}}))
	for key, want := range map[string]string{"skill:nube": "solo se muestra", "skill:proy": "es de un proyecto"} {
		_, err := e.Svc.Transfer(ctx, transferReq(app.ExtSelection{Refs: refs(key)}), e.Conf)
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: %v", key, err)
		}
	}
}

func TestTransferSecretsStrippedUnlessAsked(t *testing.T) {
	sec := domain.SecretRef{Name: "DB_TOKEN", Value: "s3cr3t-value"}
	for _, with := range []bool{false, true} {
		src := claudeTool(map[string][]domain.ExtPayload{"default": {exttest.MCP("db", "run", sec)}})
		e := exttest.NewEnv(t, twoAccounts, src)
		req := transferReq(app.ExtSelection{Refs: refs("mcp:db")})
		req.Install.WithSecrets = with
		res, err := e.Svc.Transfer(ctx, req, e.Conf)
		if err != nil {
			t.Fatal(err)
		}
		got := src.Planned[0].Payloads[0].Secrets
		if with != (len(got) == 1) {
			t.Errorf("with=%v: el escritor recibió %d secretos", with, len(got))
		}
		asked := strings.Join(e.Conf.AskedIDs(), ",")
		if with != strings.Contains(asked, domain.ConfirmWithSecrets) {
			t.Errorf("with=%v: preguntas %s", with, asked)
		}
		if len(res.Preview.SecretNames) != 1 || res.Preview.SecretNames[0] != "DB_TOKEN" || res.Preview.WithSecrets != with {
			t.Errorf("with=%v: vista %+v", with, res.Preview)
		}
		for _, w := range res.Preview.Warnings {
			if strings.Contains(w.Text, "s3cr3t") {
				t.Errorf("un aviso muestra el valor secreto: %q", w.Text)
			}
		}
	}
}

func TestTransferWarnsMachineScopeAndLossy(t *testing.T) {
	src := claudeTool(map[string][]domain.ExtPayload{"default": {exttest.Skill("a", "a")}})
	dst := exttest.New(domain.ToolAgy)
	dst.Machine = map[domain.ExtKind]bool{domain.ExtSkill: true}
	dst.Lossy = true
	e := exttest.NewEnv(t, twoAccounts, src, dst)
	req := app.ExtTransferRequest{From: app.Target{Tool: domain.ToolClaude}, To: app.Target{Tool: domain.ToolAgy},
		Select: app.ExtSelection{Refs: refs("skill:a")}}
	res, err := e.Svc.Transfer(ctx, req, e.Conf)
	if err != nil {
		t.Fatal(err)
	}
	var machine bool
	for _, w := range res.Preview.Warnings {
		machine = machine || w.Code == domain.WarnMachineScope
	}
	if !machine {
		t.Errorf("faltó el aviso de alcance del equipo: %+v", res.Preview.Warnings)
	}
	if len(res.Preview.Plan.Warnings) != 1 || res.Preview.Plan.Warnings[0].Code != domain.WarnLossy {
		t.Errorf("el aviso de pérdida del escritor debe conservarse: %+v", res.Preview.Plan.Warnings)
	}
}

func TestTransferDefaultsDestinationToolToSource(t *testing.T) {
	e, tool := pair(t)
	req := transferReq(app.ExtSelection{Refs: refs("skill:uno")})
	req.To.Tool = ""
	if _, err := e.Svc.Transfer(ctx, req, e.Conf); err != nil || tool.Planned[0].Account.Tool != domain.ToolClaude {
		t.Errorf("To.Tool vacío: %v", err)
	}
}
