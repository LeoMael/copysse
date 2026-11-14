package codex

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"copysse/internal/app"
	"copysse/internal/app/contracttest"
	"copysse/internal/domain"
)

func TestContract(t *testing.T) {
	contracttest.TestAll(t, func(t testing.TB) (app.Tool, domain.Account, contracttest.Fixture) {
		base := env(t)
		home, cwd := fakeHome(t, base)
		dest := filepath.Join(base, "dest", "aqui")
		mkdir(t, dest)
		tool := &Tool{Bin: fakeCodex(t)}
		write(t, filepath.Join(home, "AGENTS.md"), "# agentes\n")
		return tool, account(domain.DefaultAccount, home), contracttest.Fixture{
			SessionIDs: []string{idMain, idMain2},
			Cwd:        cwd,
			DestCwd:    dest,
			NewTarget: func(t testing.TB) domain.Account {
				h := filepath.Join(base, "codexB")
				if err := os.MkdirAll(h, 0o700); err != nil {
					t.Fatal(err)
				}
				return account("destino", h)
			},
			Auth: contractAuth(t, home),
		}
	})
}

// Secretos del auth.json de la cuenta de contrato.
const (
	contractAccess  = "eyJ-CONTRATO-acceso"
	contractRefresh = "rt-CONTRATO-refresco"
)

// contractAuth deja un auth.json con sesión de ChatGPT en home. En Windows
// no hay codex falso (Status fallaría): se omite TestAuth.
func contractAuth(t testing.TB, home string) *contracttest.AuthFixture {
	if runtime.GOOS == "windows" {
		return nil
	}
	write(t, filepath.Join(home, AuthFile), `{"OPENAI_API_KEY":null,"tokens":{"id_token":"x","access_token":"`+
		contractAccess+`","refresh_token":"`+contractRefresh+`","account_id":"a"},"last_refresh":"2026-11-01T00:00:00Z"}`)
	return &contracttest.AuthFixture{Secrets: []string{contractAccess, contractRefresh}}
}
