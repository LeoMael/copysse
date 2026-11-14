package codex

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"copysse/internal/domain"
	"copysse/internal/fsplan"
	"copysse/internal/infra/installer"
)

func TestPlanProvision(t *testing.T) {
	base := env(t)
	from, to := filepath.Join(base, "codexA"), filepath.Join(base, "codexB")
	write(t, filepath.Join(from, ConfigFile), "model = \"o3\"\n")
	write(t, filepath.Join(from, "prompts", "p.md"), "hola")
	write(t, authPath(from), authChatGPT)
	tool, ctx := &Tool{}, context.Background()
	plan, err := tool.PlanProvision(ctx, account("default", from), account("nueva", to), []string{"config", "prompts", "skills"})
	if err != nil {
		t.Fatal(err)
	}
	if len(plan.Items) != 2 || len(plan.Missing) != 1 || plan.Missing[0] != "skills" || !hasWarning(plan.Warnings, domain.WarnSensitive) {
		t.Fatalf("plan: %+v", plan)
	}
	if _, err := os.Stat(to); err == nil {
		t.Fatal("PlanProvision no debe crear nada")
	}
	mkdir(t, to)
	if _, err := (installer.Installer{}).Apply(ctx, plan.Install, fsplan.ApplyOptions{BackupRoot: t.TempDir()}); err != nil {
		t.Fatal(err)
	}
	if read(t, filepath.Join(to, "prompts", "p.md")) != "hola" || read(t, filepath.Join(to, ConfigFile)) == "" {
		t.Error("no se copió la configuración")
	}
	if _, err := os.Stat(authPath(to)); err == nil {
		t.Error("auth.json nunca se copia")
	}
	if _, err := tool.PlanProvision(ctx, account("default", from), account("nueva", to), []string{"auth"}); err == nil {
		t.Error("un elemento desconocido debería fallar")
	}
}
