package contracttest

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"slices"

	"copysse/internal/app"
	"copysse/internal/domain"
	"copysse/internal/fsplan"
)

// fakeSecret es el secreto que newFake deja en <home>/creds.json.
const fakeSecret = "sk-FAKE-SECRETO"

var (
	_ app.AuthProvider       = (*fakeTool)(nil)
	_ app.AccountProvisioner = (*fakeTool)(nil)
)

func (f *fakeTool) Status(_ context.Context, acc domain.Account) (domain.AuthStatus, error) {
	st := domain.AuthStatus{Verified: true, LoggedIn: true, Method: "creds"}
	switch f.broken {
	case "status-writes":
		_ = os.WriteFile(filepath.Join(acc.Home, "estado"), []byte("x"), 0o600)
	case "status-leaks":
		st.Detail = "sesión con " + fakeSecret
	}
	return st, nil
}

func (f *fakeTool) Export(_ context.Context, acc domain.Account, mode domain.AuthMode) (domain.SecretPayload, []domain.Warning, error) {
	if mode != domain.AuthCreds {
		return domain.SecretPayload{}, nil, fmt.Errorf("solo creds: %w", app.ErrUnsupported)
	}
	data, err := os.ReadFile(filepath.Join(acc.Home, "creds.json"))
	if err != nil {
		return domain.SecretPayload{}, nil, fmt.Errorf("leer las credenciales: %w", err)
	}
	ws := []domain.Warning{{Code: domain.WarnSensitive, Text: "la carga lleva las credenciales"}}
	if f.broken == "export-leaks" {
		ws = append(ws, domain.Warning{Text: "credenciales: " + string(data)})
	}
	return domain.SecretPayload{Format: domain.SecretFormat, Tool: domain.ToolCodex, Mode: mode, Data: string(data)}, ws, nil
}

func (f *fakeTool) Import(_ context.Context, acc domain.Account, p domain.SecretPayload) (*app.AuthImportResult, error) {
	if err := p.Validate(); err != nil && f.broken != "import-accepts" {
		if f.broken == "import-raw-error" {
			return nil, fmt.Errorf("carga no válida: %s", p.Data)
		}
		return nil, err
	}
	dst := filepath.Join(acc.Home, "creds.json")
	if err := os.MkdirAll(acc.Home, 0o700); err != nil {
		return nil, err
	}
	return &app.AuthImportResult{Mode: p.Mode, Written: []string{dst}}, os.WriteFile(dst, []byte(p.Data), 0o600)
}

func (f *fakeTool) ProvisionItems() (all, defaults []string) {
	if f.broken == "defaults-extra" {
		return []string{"config", "hooks"}, []string{"config", "otra"}
	}
	return []string{"config", "hooks"}, []string{"config"}
}

func (f *fakeTool) PlanProvision(_ context.Context, from, to domain.Account, items []string) (*app.ProvisionPlan, error) {
	all, _ := f.ProvisionItems()
	plan := &app.ProvisionPlan{}
	for _, k := range items {
		if !slices.Contains(all, k) && f.broken != "provision-unknown" {
			return nil, fmt.Errorf("no sé copiar %q", k)
		}
		if k != "config" {
			plan.Missing = append(plan.Missing, k)
			continue
		}
		dst := filepath.Join(to.Home, "config.json")
		if f.broken == "provision-outside" {
			dst = filepath.Join(f.base, "fuera", "config.json")
		}
		plan.Items = append(plan.Items, k)
		plan.Install.Ops = append(plan.Install.Ops, fsplan.Put{Dst: dst, Src: filepath.Join(from.Home, "config.json")})
	}
	return plan, nil
}
