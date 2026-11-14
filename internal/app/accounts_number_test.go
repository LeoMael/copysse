package app

import (
	"context"
	"errors"
	"strconv"
	"testing"

	"copysse/internal/domain"
)

func TestNextAccount(t *testing.T) {
	ctx := context.Background()
	e := newAccountsEnv()
	if name, cmd, err := e.svc.NextAccount(ctx, domain.ToolClaude); err != nil || name != "2" || cmd != "claude2" {
		t.Fatalf("primera = %q %q %v", name, cmd, err)
	}
	// 2 registrada, el comando claude3 lo usa otra cuenta y la carpeta de la
	// 4 ya existe: la siguiente libre es la 5.
	_ = e.repo.Save(ctx, domain.Account{Tool: domain.ToolClaude, Name: "2", Home: "/home/u/.fake-2", Command: "x2"})
	_ = e.repo.Save(ctx, domain.Account{Tool: domain.ToolCodex, Name: "w", Home: "/c-w", Command: "claude3"})
	e.homes.existing["/home/u/.fake-4"] = true
	if name, cmd, err := e.svc.NextAccount(ctx, domain.ToolClaude); err != nil || name != "5" || cmd != "claude5" {
		t.Fatalf("siguiente = %q %q %v", name, cmd, err)
	}
	if _, _, err := e.svc.NextAccount(ctx, domain.ToolAgy); !errors.Is(err, ErrUnsupported) {
		t.Errorf("sin cuentas: %v", err)
	}
	for n := 5; n <= maxNumbered; n++ {
		e.homes.existing["/home/u/.fake-"+strconv.Itoa(n)] = true
	}
	if _, _, err := e.svc.NextAccount(ctx, domain.ToolClaude); err == nil {
		t.Error("sin números libres y sin error")
	}
}

// Add sin nombre crea la siguiente numerada; con nombre, el comando sigue
// siendo <herramienta>-<nombre> y las reglas de siempre aplican.
func TestAddAccountNumbered(t *testing.T) {
	ctx := context.Background()
	e := newAccountsEnv()
	res, err := e.svc.Add(ctx, AddAccountRequest{Tool: domain.ToolClaude}, e.cf)
	if err != nil {
		t.Fatal(err)
	}
	if a := res.Preview.Account; a.Name != "2" || a.Command != "claude2" || a.Home != "/home/u/.fake-2" {
		t.Errorf("cuenta = %+v", a)
	}
	pv, err := e.svc.PlanAdd(ctx, AddAccountRequest{Tool: domain.ToolClaude, Command: "mio"})
	if err != nil || pv.Account.Name != "3" || pv.Account.Command != "mio" {
		t.Errorf("con comando propio: %+v %v", pv, err)
	}
	if _, err := e.svc.PlanAdd(ctx, AddAccountRequest{Tool: domain.ToolClaude, Command: "claude2"}); err == nil {
		t.Error("comando duplicado sin error")
	}
	if _, err := e.svc.PlanAdd(ctx, AddAccountRequest{Tool: domain.ToolClaude, Command: "claude"}); err == nil {
		t.Error("comando reservado sin error")
	}
}
