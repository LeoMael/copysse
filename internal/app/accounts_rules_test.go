package app

import (
	"context"
	"errors"
	"strings"
	"testing"

	"copysse/internal/app/apptest"
	"copysse/internal/domain"
)

// codexLike es una herramienta con cuentas pero sin AuthLogout ni
// AccountProvisioner.
func codexLike() *bareTool {
	return &bareTool{id: domain.ToolCodex, layout: testLayout("CODEX_FAKE"), found: true}
}

func TestUseSwitchesActive(t *testing.T) {
	e := newAccountsEnv()
	ctx := context.Background()
	res, err := e.svc.Use(ctx, Target{Tool: domain.ToolClaude, Account: "alfa"}, domain.ShellSh, true)
	if err != nil || !res.Switched || !res.Account.Active || res.ToolCmd != "claude" || len(res.ShellFiles) != 1 {
		t.Fatalf("Use alfa = %+v, %v", res, err)
	}
	if e.repo.Active[domain.ToolClaude] != "alfa" {
		t.Errorf("activa guardada = %v", e.repo.Active)
	}
	if got := e.shell.got; len(got) == 0 || !activeIn(got, "alfa") {
		t.Errorf("las funciones no se regeneraron con la activa: %+v", got)
	}
	res, err = e.svc.Use(ctx, Target{Tool: domain.ToolClaude, Account: domain.DefaultAccount}, domain.ShellSh, true)
	if err != nil || !res.Switched || res.Account.Active || e.repo.Active[domain.ToolClaude] != "" {
		t.Fatalf("Use default = %+v, %v (%v)", res, err, e.repo.Active)
	}
	if _, err := e.svc.Use(ctx, Target{Tool: domain.ToolAgy}, domain.ShellSh, true); !errors.Is(err, ErrUnsupported) {
		t.Errorf("agy sin cuentas: %v", err)
	}
	e.repo.ActiveErr = errFake
	if _, err := e.svc.Use(ctx, Target{Tool: domain.ToolClaude, Account: "alfa"}, domain.ShellSh, true); !errors.Is(err, errFake) {
		t.Errorf("fallo al guardar: %v", err)
	}
}

func activeIn(accs []domain.Account, name string) bool {
	for _, a := range accs {
		if a.Name == name && a.Active {
			return true
		}
	}
	return false
}

func TestOverviewAllTools(t *testing.T) {
	e := newAccountsEnv()
	// "usada" tiene su carpeta principal (MainHome = /home/u/.fake) y "sin-usar" no.
	usada := &bareTool{id: "usada", layout: testLayout("USADA")}
	sinUsar := &bareTool{id: "sin-usar", layout: apptest.Layout{Dir: "/home/u/.fake", Env: "X", Main: "/nada"}}
	e.homes.existing["/home/u/.fake"] = true
	e.build(apptest.Source[Tool]{e.tool, codexLike(), &bareTool{id: domain.ToolAgy}, usada, sinUsar}, e.shell)
	rows, err := e.ov.Overview(context.Background(), "")
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, r := range rows {
		got = append(got, string(r.Account.Tool)+"/"+r.Account.Name)
	}
	if strings.Join(got, ",") != "claude/default,claude/alfa,claude/zeta,codex/default,codex/otra,usada/default" {
		t.Fatalf("filas = %v", got)
	}
}

func TestRemoveLogoutUnsupportedWarnsFirst(t *testing.T) {
	e := newAccountsEnv()
	e.build(apptest.Source[Tool]{e.tool, codexLike()}, e.shell)
	e.homes.existing["/c"] = true
	res, err := e.svc.Remove(context.Background(), RemoveAccountRequest{Tool: domain.ToolCodex, Name: "otra", Logout: true}, e.cf)
	if err != nil {
		t.Fatal(err)
	}
	if res.Preview.Logout || res.LoggedOut || len(res.Warnings) != 0 {
		t.Errorf("no debe prometer ni intentar el logout: %+v", res)
	}
	if ws := res.Preview.Warnings; len(ws) != 1 || !strings.Contains(ws[0].Text, "no permite cerrar la sesión") {
		t.Errorf("el aviso debe ir en la vista previa (antes de confirmar): %+v", ws)
	}
}

func TestResolveMessages(t *testing.T) {
	e := newAccountsEnv()
	e.build(apptest.Source[Tool]{e.tool, codexLike(), &bareTool{id: "opencode"}}, e.shell)
	ctx := context.Background()
	cases := []struct {
		tool     domain.ToolID
		want     string
		notWant  string
		accounts bool
	}{
		{domain.ToolClaude, "copysse account add nadie)", " -t ", true},
		{domain.ToolCodex, "copysse account add nadie -t codex", "", true},
		{"opencode", "no tiene cuentas propias", "account add", false},
	}
	for _, c := range cases {
		_, err := e.res.Resolve(ctx, c.tool, "nadie")
		if err == nil || !strings.Contains(err.Error(), c.want) || (c.notWant != "" && strings.Contains(err.Error(), c.notWant)) {
			t.Errorf("%s: %v", c.tool, err)
		}
	}
}

func TestAddCopyDefaultsAndUnsupported(t *testing.T) {
	e := newAccountsEnv()
	e.tool.provision = &ProvisionPlan{Items: []string{"a"}}
	ctx := context.Background()
	if _, err := e.svc.Add(ctx, AddAccountRequest{Tool: domain.ToolClaude, Name: "n", CopyDefaults: true}, e.cf); err != nil {
		t.Fatal(err)
	}
	if strings.Join(e.tool.gotItems, ",") != "a" {
		t.Errorf("por defecto se copia lo de ProvisionItems: %v", e.tool.gotItems)
	}
	e.build(apptest.Source[Tool]{e.tool, codexLike()}, e.shell)
	if _, err := e.svc.Add(ctx, AddAccountRequest{Tool: domain.ToolCodex, Name: "m", Copy: []string{"x"}}, e.cf); err == nil ||
		!strings.Contains(err.Error(), "no sabe copiar") {
		t.Errorf("--copy sin AccountProvisioner: %v", err)
	}
	if _, err := e.svc.Add(ctx, AddAccountRequest{Tool: domain.ToolCodex, Name: "m", CopyDefaults: true}, e.cf); err != nil {
		t.Errorf("sin AccountProvisioner y sin --copy no es un error: %v", err)
	}
}

func TestReservedCommandMessage(t *testing.T) {
	e := newAccountsEnv()
	e.build(apptest.Source[Tool]{e.tool, codexLike()}, e.shell)
	_, err := e.svc.Add(context.Background(), AddAccountRequest{Tool: domain.ToolClaude, Name: "n", Command: "codex"}, e.cf)
	if err == nil || !strings.Contains(err.Error(), "herramienta codex") || strings.Contains(err.Error(), "propia herramienta") {
		t.Errorf("mensaje: %v", err)
	}
}
