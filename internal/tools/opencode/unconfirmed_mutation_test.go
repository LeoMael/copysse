package opencode

// Prueba de mutación de contracttest.TestImportUnconfirmed: un adaptador que
// ejecuta git antes de que se confirme la carpeta de destino tiene que hacer
// FALLAR la prueba de contrato. contracttest.Record la ejecuta en el mismo
// proceso y devuelve lo que anotó.

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"copysse/internal/app"
	"copysse/internal/app/contracttest"
	"copysse/internal/domain"
)

// gitBeforeConfirm es el adaptador de opencode con un fallo deliberado:
// examina el proyecto con git (como quien busca la raíz del repositorio) en
// cuanto app lo busca en el registro, antes de preguntar por el destino.
type gitBeforeConfirm struct{ *Tool }

func (g gitBeforeConfirm) ID() domain.ToolID {
	runTestGit()
	return g.Tool.ID()
}

// gitAfterConfirm ejecuta git al planificar, que app solo hace después de
// confirmar el destino: es correcto y el contrato no debe quejarse.
type gitAfterConfirm struct{ *Tool }

func (g gitAfterConfirm) PlanNativeImport(ctx context.Context, acc domain.Account, src app.BundleView, req app.ImportRequest) (*app.NativeImportPlan, error) {
	runTestGit()
	return g.Tool.PlanNativeImport(ctx, acc, src, req)
}

// runTestGit ejecuta `git rev-parse --show-toplevel` solo si el git del PATH
// es el falso de contracttest (bajo la carpeta temporal): nunca el real.
func runTestGit() {
	p, err := exec.LookPath("git")
	if err != nil || !strings.HasPrefix(p, filepath.Clean(os.TempDir())+string(filepath.Separator)) {
		return
	}
	_ = exec.Command(p, "rev-parse", "--show-toplevel").Run()
}

func TestImportUnconfirmedCatchesGitMutant(t *testing.T) {
	setupFake(t)
	for _, c := range []struct {
		name  string
		tool  func(t testing.TB) app.Tool
		fails bool
	}{
		{"git-antes-de-confirmar", func(t testing.TB) app.Tool { return gitBeforeConfirm{newTool(t)} }, true},
		{"git-tras-confirmar", func(t testing.TB) app.Tool { return gitAfterConfirm{newTool(t)} }, false},
	} {
		t.Run(c.name, func(t *testing.T) {
			out := contracttest.Record(t, func(tb testing.TB) {
				contracttest.TestImportUnconfirmed(tb, func(t testing.TB) (app.Tool, domain.Account, contracttest.Fixture) {
					return c.tool(t), defaultAcc, contracttest.Fixture{
						SessionIDs: []string{"ses_AAA111", "ses_BBB222"},
						Cwd:        t.TempDir(),
						NewTarget:  func(testing.TB) domain.Account { return defaultAcc },
					}
				})
			})
			switch {
			case out.Skipped != "":
				t.Fatalf("la prueba de contrato se saltó: %s", out.Skipped)
			case c.fails && !strings.Contains(strings.Join(out.Errors, "\n"), "se ejecutó git en una carpeta sin confirmar"):
				t.Fatalf("ImportUnconfirmed no detectó git antes de confirmar: %q", out.Errors)
			case !c.fails && out.Failed():
				t.Fatalf("el control debía pasar: %q", out.Errors)
			}
		})
	}
}
