package main

import (
	"bytes"
	"context"
	"os"
	"strings"
	"testing"

	"copysse/internal/app/apptest/exttest"
	"copysse/internal/domain"
)

// extFixture es la CLI de ext con herramientas falsas en memoria
// (internal/app/apptest/exttest): claude con las cuentas default y trabajo,
// codex con la principal y opencode sin extensiones.
type extFixture struct {
	t      *testing.T
	env    *exttest.Env
	claude *exttest.Tool
	codex  *exttest.Tool
}

func newExtFixture(t *testing.T) *extFixture {
	t.Helper()
	claude, codex := exttest.New(domain.ToolClaude), exttest.New(domain.ToolCodex)
	claude.Accounts["default"] = []domain.ExtPayload{exttest.Skill("revisar", "v1"), exttest.Skill("deploy", "d1")}
	claude.Accounts["trabajo"] = []domain.ExtPayload{exttest.Skill("revisar", "v2")}
	accs := exttest.Accounts{Names: map[domain.ToolID][]string{domain.ToolClaude: {"trabajo"}}}
	env := exttest.NewEnv(t, accs, claude, codex, exttest.Bare{Name: domain.ToolOpenCode})
	return &extFixture{t: t, env: env, claude: claude, codex: codex}
}

// cli es la CLI de prueba conectada a los dobles.
func (f *extFixture) cli(out *bytes.Buffer) *cli {
	c := testCLI(out, out)
	c.extWire = func(context.Context) (*extEnv, error) {
		return &extEnv{svc: f.env.Svc, accounts: f.env.Accounts}, nil
	}
	return c
}

// run ejecuta un comando y devuelve su salida (la normal y la de errores).
func (f *extFixture) run(args ...string) (string, error) {
	f.t.Helper()
	var out bytes.Buffer
	err := f.cli(&out).run(context.Background(), args)
	return out.String(), err
}

// runWith es run con in como entrada (una tubería, no una terminal).
func (f *extFixture) runWith(in string, args ...string) (string, error) {
	f.t.Helper()
	r, w, err := os.Pipe()
	if err != nil {
		f.t.Fatal(err)
	}
	defer r.Close()
	if _, err := w.WriteString(in); err != nil {
		f.t.Fatal(err)
	}
	w.Close()
	var out bytes.Buffer
	c := f.cli(&out)
	c.promptIn = r
	err = c.run(context.Background(), args)
	return out.String(), err
}

// applied son los planes que se llegaron a ejecutar (sin los --dry-run).
func (f *extFixture) applied() int {
	n := 0
	for _, o := range f.env.FS.Opts {
		if !o.DryRun {
			n++
		}
	}
	return n
}

func mustContain(t *testing.T, got string, want ...string) {
	t.Helper()
	for _, w := range want {
		if !strings.Contains(got, w) {
			t.Errorf("falta %q en:\n%s", w, got)
		}
	}
}

func mustNotContain(t *testing.T, got string, bad ...string) {
	t.Helper()
	for _, b := range bad {
		if strings.Contains(got, b) {
			t.Errorf("sobra %q en:\n%s", b, got)
		}
	}
}

func mustFail(t *testing.T, err error, want ...string) {
	t.Helper()
	if err == nil {
		t.Fatalf("se esperaba un error con %q", want)
	}
	mustContain(t, err.Error(), want...)
}

// secretSkill es una skill con un valor secreto (para probar --with-secrets).
func secretSkill(name string) domain.ExtPayload {
	p := exttest.Skill(name, "s-"+name)
	p.Ext.HasSecrets = true
	p.Secrets = []domain.SecretRef{{Name: "TOKEN_" + strings.ToUpper(name), Value: "valor-secreto-" + name}}
	return p
}
