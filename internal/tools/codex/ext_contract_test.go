package codex

import (
	"path/filepath"
	"testing"

	"copysse/internal/app"
	"copysse/internal/app/contracttest"
	"copysse/internal/domain"
)

// El adaptador cumple el contrato común de los puertos de extensiones.
func TestExtContract(t *testing.T) {
	contracttest.TestExtensions(t, func(t testing.TB) (app.Tool, domain.Account, contracttest.ExtFixture) {
		e := newExtEnv(t)
		putSkill(t, filepath.Join(e.acc.Home, "skills"), "alpha", "alpha")
		putSkill(t, filepath.Join(e.acc.Home, "skills"), "runner", "runner")
		write(t, filepath.Join(e.acc.Home, "skills", "runner", "scripts", "run.sh"), "#!/bin/sh\necho hi\n")
		putSkill(t, filepath.Join(e.acc.Home, "skills", ".system"), "builtin", "builtin")
		putSkill(t, e.shared, "shared", "shared")
		write(t, filepath.Join(e.acc.Home, "prompts", "review.md"), "---\ndescription: revisa\nargument-hint: FILE\n---\nRevisa $1\n")
		write(t, filepath.Join(e.acc.Home, "AGENTS.md"), "# reglas\n")
		return e.tool, e.acc, contracttest.ExtFixture{
			Keys:  []string{"skill:alpha", "skill:runner", "skill:shared", "command:review", "rule:instructions"},
			Roots: []string{e.shared},
			NewTarget: func(t testing.TB) domain.Account {
				h := filepath.Join(e.base, "codexB")
				mkdir(t, h)
				return account("destino", h)
			},
		}
	})
}
