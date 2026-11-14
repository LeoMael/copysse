package claude

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"

	"copysse/internal/app"
	"copysse/internal/app/contracttest"
	"copysse/internal/domain"
)

const (
	contractA = "aaaaaaaa-0000-4000-8000-000000000001"
	contractB = "bbbbbbbb-0000-4000-8000-000000000002"
)

// TestContract pasa las pruebas de contrato comunes con una carpeta de
// Claude sintética: dos sesiones del mismo proyecto (una con carpeta
// hermana y checkpoints) y una cuenta destino vacía.
func TestContract(t *testing.T) {
	contracttest.TestAll(t, func(t testing.TB) (app.Tool, domain.Account, contracttest.Fixture) {
		base := isolate(t)
		home := filepath.Join(base, "home", ".claude")
		t.Setenv(EnvConfigDir, home)
		cwd := filepath.Join(base, "src", "proyecto")
		mkdir(t, cwd)
		proj := filepath.Join(home, "projects", enc(cwd))
		writeContractSession(t, proj, contractA, cwd, time.Now().Add(-2*time.Hour))
		writeContractSession(t, proj, contractB, cwd, time.Now().Add(-time.Hour))
		write(t, filepath.Join(proj, contractB, "subagents", "agent-1.jsonl"), `{"cwd":"`+cwd+`","isSidechain":true}`+"\n")
		write(t, filepath.Join(home, "file-history", contractB, "f1"), "v1")
		dest := filepath.Join(base, "dst", "proyecto")
		write(t, filepath.Join(home, "settings.json"), `{"model":"opus"}`)
		write(t, filepath.Join(home, "CLAUDE.md"), "# notas\n")
		return newTestTool(t, nil), account(home), contracttest.Fixture{
			SessionIDs: []string{contractA, contractB},
			Cwd:        cwd,
			DestCwd:    dest,
			NewTarget: func(t testing.TB) domain.Account {
				h := filepath.Join(base, "home", ".claude-destino")
				return domain.Account{Tool: domain.ToolClaude, Name: "destino", Home: h}
			},
			Auth: contractAuth(t, home),
		}
	})
}

// Secretos de las credenciales de la cuenta de contrato.
const (
	contractAccess  = "sk-ant-oat01-CONTRATO-acceso"
	contractRefresh = "sk-ant-ort01-CONTRATO-refresco"
)

// contractAuth deja credenciales en home y un claude falso en el PATH (para
// que Status no use el real ni la red). En Windows no hay claude falso: se
// omite TestAuth.
func contractAuth(t testing.TB, home string) *contracttest.AuthFixture {
	if runtime.GOOS == "windows" {
		return nil
	}
	fakeClaude(t)
	write(t, filepath.Join(home, CredentialsFile), `{"claudeAiOauth":{"accessToken":"`+contractAccess+
		`","refreshToken":"`+contractRefresh+`","expiresAt":1790000000000,"scopes":["user:inference"]}}`)
	return &contracttest.AuthFixture{Secrets: []string{contractAccess, contractRefresh}}
}

func writeContractSession(t testing.TB, proj, id, cwd string, mt time.Time) {
	t.Helper()
	p := filepath.Join(proj, id+".jsonl")
	write(t, p, jsonLine(t, map[string]any{"type": "user", "cwd": cwd, "version": "2.1.0",
		"message": map[string]any{"role": "user", "content": "hola " + id}}))
	if err := os.Chtimes(p, mt, mt); err != nil {
		t.Fatal(err)
	}
}
