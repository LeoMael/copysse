package main

import (
	"bytes"
	"context"
	"errors"
	"strings"
	"testing"

	"copysse/internal/app"
	"copysse/internal/app/apptest/exttest"
	"copysse/internal/domain"
	"copysse/internal/fsplan"
)

func TestExtListShowsInventory(t *testing.T) {
	f := newExtFixture(t)
	out, err := f.run("ext", "list")
	if err != nil {
		t.Fatal(err)
	}
	mustContain(t, out, "Skills (2)", "revisar", "deploy", "copiable")
	if q := f.claude.Listed[0]; q.IncludeInfoOnly || len(q.Kinds) != 0 || q.Project != "" {
		t.Errorf("consulta por defecto: %+v", q)
	}

	out, err = f.run("ext", "list", "--account", "trabajo", "--kind", "skill", "--all-info", "--project", t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	mustContain(t, out, "Skills (1)", "revisar")
	mustNotContain(t, out, "deploy")
	q := f.claude.Listed[len(f.claude.Listed)-1]
	if !q.IncludeInfoOnly || len(q.Kinds) != 1 || q.Kinds[0] != domain.ExtSkill || q.Project == "" {
		t.Errorf("consulta con opciones: %+v", q)
	}

	out, err = f.run("ext", "list", "--kind", "command")
	if err != nil || !strings.Contains(out, "No hay extensiones") {
		t.Errorf("sin comandos: %v\n%s", err, out)
	}
	if out, err = f.run("ext", "list", "-t", "codex"); err != nil || !strings.Contains(out, "No hay extensiones") {
		t.Errorf("codex vacío: %v\n%s", err, out)
	}
}

func TestExtListErrors(t *testing.T) {
	f := newExtFixture(t)
	for _, c := range []struct {
		args []string
		want string
	}{
		{[]string{"ext", "list", "-t", "opencode"}, "no soportado"},
		{[]string{"ext", "list", "--account", "nada"}, "cuenta"},
		{[]string{"ext", "list", "--kind", "skill,foo"}, `tipo de extensión desconocido "foo"`},
		{[]string{"ext", "list", "--kind", "mcp"}, "todavía no se puede llevar"},
		{[]string{"ext", "list", "-t", "nada"}, "herramienta desconocida"},
		{[]string{"ext", "list", "sobra"}, "no admite argumentos sueltos"},
		{[]string{"ext", "nada"}, "acción desconocida: ext nada"},
	} {
		_, err := f.run(c.args...)
		if err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%v: err = %v, quería %q", c.args, err, c.want)
		}
	}
	// La pista de «no soportado» dice qué herramientas sí pueden.
	_, err := f.run("ext", "list", "-t", "opencode")
	if !strings.Contains(err.Error(), "claude") || !strings.Contains(err.Error(), "pueden recibirlas") {
		t.Errorf("sin pista: %v", err)
	}
}

func TestExtHelp(t *testing.T) {
	f := newExtFixture(t)
	for _, args := range [][]string{{"ext"}, {"ext", "help"}, {"ext", "--help"}, {"ext", "-h"}} {
		out, err := f.run(args...)
		if err != nil {
			t.Fatalf("%v: %v", args, err)
		}
		mustContain(t, out, "copysse ext list", "copysse ext diff", "copysse ext copy", "copysse ext export",
			"copysse ext import", "Ejemplos:", "--codex-agents-dir", "skill, command, agent o rule")
		mustNotContain(t, out, "{{")
	}
	out, _ := runOut(t, "--help")
	mustContain(t, out, "copysse ext list", "copysse ext import")
}

func TestExtDiffAccounts(t *testing.T) {
	f := newExtFixture(t)
	out, err := f.run("ext", "diff", "--accounts", "default,trabajo")
	if err != nil {
		t.Fatal(err)
	}
	mustContain(t, out, "claude/default", "claude/trabajo", "skill:revisar", "distinta", "skill:deploy", "falta")
	// Sin opciones: todas las cuentas de la herramienta.
	out2, err := f.run("ext", "diff")
	if err != nil || out2 != out {
		t.Errorf("diff sin opciones: %v\n%s", err, out2)
	}
	if out3, err := f.run("ext", "diff", "--all", "--kind", "skill"); err != nil || out3 != out {
		t.Errorf("diff --all: %v\n%s", err, out3)
	}
}

func TestExtDiffAcrossTools(t *testing.T) {
	f := newExtFixture(t)
	out, err := f.run("ext", "diff", "-t", "claude,codex")
	if err != nil {
		t.Fatal(err)
	}
	mustContain(t, out, "claude/default", "codex/default", "falta")
	out, err = f.run("ext", "diff", "--accounts", "claude:trabajo,codex:default")
	if err != nil {
		t.Fatal(err)
	}
	mustContain(t, out, "claude/trabajo", "codex/default")
	// opencode no tiene extensiones: se omite con un aviso.
	out, err = f.run("ext", "diff", "-t", "claude,opencode")
	if err != nil {
		t.Fatal(err)
	}
	mustContain(t, out, "claude/default", "opencode no tiene extensiones")
}

func TestExtDiffErrors(t *testing.T) {
	f := newExtFixture(t)
	for _, c := range []struct {
		args []string
		want string
	}{
		{[]string{"ext", "diff", "--all", "--accounts", "a,b"}, "se excluyen"},
		{[]string{"ext", "diff", "--accounts", "trabajo"}, "al menos dos cuentas"},
		{[]string{"ext", "diff", "--accounts", "a,b", "-t", "claude,codex"}, "HERRAMIENTA:CUENTA"},
		{[]string{"ext", "diff", "--all-tools", "-t", "claude"}, "se excluyen"},
		{[]string{"ext", "diff", "-t", "opencode"}, "no soportado"},
		{[]string{"ext", "diff", "--accounts", "default,nada"}, "cuenta"},
		{[]string{"ext", "diff", "--accounts", "claude:,codex"}, "falta el nombre de la cuenta"},
		{[]string{"ext", "diff", "-t", "claude,xx"}, "herramienta desconocida"},
		{[]string{"ext", "diff", "--kind", "zz"}, "tipo de extensión desconocido"},
	} {
		_, err := f.run(c.args...)
		if err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%v: err = %v, quería %q", c.args, err, c.want)
		}
	}
}

func TestDiffAllToolsOnlyToolsWithExtensions(t *testing.T) {
	ids, err := diffFlags{allTools: true}.toolSet()
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, id := range ids {
		got = append(got, string(id))
	}
	if !strings.Contains(strings.Join(got, ","), "claude") || strings.Contains(strings.Join(got, ","), "opencode") {
		t.Errorf("--all-tools: %v", got)
	}
}

func TestExtCopyDryRunWritesNothing(t *testing.T) {
	f := newExtFixture(t)
	out, err := f.run("ext", "copy", "--from", "claude", "--to", "claude:trabajo", "--kind", "skill", "--dry-run")
	if err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	mustContain(t, out, "Pasar extensiones de claude", "a claude (trabajo)", "skill:deploy", "--dry-run: no se escribió nada")
	if f.applied() != 0 || len(f.env.FS.Opts) != 1 || !f.env.FS.Opts[0].DryRun {
		t.Errorf("--dry-run escribió: %+v", f.env.FS.Opts)
	}
	if len(f.env.Conf.Asked) != 0 {
		t.Errorf("--dry-run preguntó: %v", f.env.Conf.Asked)
	}
}

func TestExtCopyAsksAndCancelsWithoutTerminal(t *testing.T) {
	f := newExtFixture(t)
	out, err := f.run("ext", "copy", "--from", "claude", "--to", "claude:trabajo", "--all")
	mustFail(t, err, "cancelado", "usa -y")
	mustContain(t, out, "skill:deploy", "[s/N]")
	if f.applied() != 0 || len(f.env.FS.Plans) != 0 {
		t.Errorf("escribió sin confirmar: %+v", f.env.FS.Plans)
	}
}

func TestExtCopyYes(t *testing.T) {
	f := newExtFixture(t)
	out, err := f.run("ext", "copy", "--from", "claude", "--to", "codex", "--name", "skill:deploy", "--replace", "--codex-agents-dir", "-y")
	if err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	mustContain(t, out, "Listo: 1 instalada", "a codex (default)", "Abre una sesión nueva")
	if f.applied() != 1 {
		t.Fatalf("planes ejecutados: %d", f.applied())
	}
	call := f.codex.Planned[0]
	if len(call.Payloads) != 1 || call.Payloads[0].Ext.Key != "skill:deploy" || !call.Req.Replace || !call.Req.Options[app.OptCodexAgentsDir] {
		t.Errorf("petición al destino: %+v", call)
	}
	if len(f.claude.Read) != 1 || f.claude.Read[0][0].Key() != "skill:deploy" {
		t.Errorf("lectura: %v", f.claude.Read)
	}
	// Sin --codex-agents-dir ni --replace la petición va limpia.
	if _, err := f.run("ext", "copy", "--from", "claude", "--to", "codex", "--kind", "skill", "-y"); err != nil {
		t.Fatal(err)
	}
	if req := f.codex.Planned[1].Req; req.Replace || req.WithSecrets || req.Options != nil {
		t.Errorf("petición por defecto: %+v", req)
	}
}

func TestExtCopyNameWithSingleKind(t *testing.T) {
	f := newExtFixture(t)
	if _, err := f.run("ext", "copy", "--from", "claude", "--to", "claude:trabajo", "--kind", "skill", "--name", "deploy,revisar", "-y"); err != nil {
		t.Fatal(err)
	}
	refs := f.claude.Read[0]
	if len(refs) != 2 || refs[0].Key() != "skill:deploy" || refs[1].Key() != "skill:revisar" {
		t.Errorf("referencias: %v", refs)
	}
}

func TestExtCopyErrors(t *testing.T) {
	f := newExtFixture(t)
	base := []string{"ext", "copy", "--from", "claude", "--to", "claude:trabajo"}
	for _, c := range []struct {
		args []string
		want string
	}{
		{[]string{"ext", "copy", "--to", "codex", "--all"}, "falta --from"},
		{[]string{"ext", "copy", "--from", "claude", "--all"}, "falta --to"},
		{[]string{"ext", "copy", "--from", "nada", "--to", "codex", "--all"}, "--from: herramienta desconocida"},
		{[]string{"ext", "copy", "--from", "claude:", "--to", "codex", "--all"}, "falta el nombre de la cuenta"},
		{base, "indica qué extensiones"},
		{append(append([]string{}, base...), "--all", "--kind", "skill"), "--all no se combina"},
		{append(append([]string{}, base...), "--name", "deploy"), "indica el tipo"},
		{append(append([]string{}, base...), "--name", "deploy", "--kind", "skill,rule"), "con varios --kind"},
		{append(append([]string{}, base...), "--name", "rule:x", "--kind", "skill"), "no coincide con --kind"},
		{append(append([]string{}, base...), "--name", "skill:"), "falta el nombre"},
		{append(append([]string{}, base...), "--name", "mcp:x"), "todavía no se puede llevar"},
		{append(append([]string{}, base...), "--kind", "foo"), "tipo de extensión desconocido"},
		{[]string{"ext", "copy", "--from", "claude", "--to", "claude:nada", "--all", "-y"}, "cuenta"},
		{[]string{"ext", "copy", "--from", "claude", "--to", "claude", "--all", "-y"}, "la misma cuenta"},
		{[]string{"ext", "copy", "--from", "claude", "--to", "opencode", "--all", "-y"}, "pueden recibirlas"},
		{[]string{"ext", "copy", "--from", "opencode", "--to", "claude", "--all", "-y"}, "no soportado"},
		{[]string{"ext", "copy", "--from", "claude", "--to", "codex", "--name", "skill:zzz", "-y"}, "skill:zzz"},
		{append(append([]string{}, base...), "--all", "sobra"), "no admite argumentos sueltos"},
	} {
		_, err := f.run(c.args...)
		if err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%v: err = %v, quería %q", c.args, err, c.want)
		}
	}
	if f.applied() != 0 {
		t.Error("un error escribió algo")
	}
}

// Sin extensiones en la selección el error dice cómo ver lo que hay, con las
// opciones de la cuenta de origen.
func TestExtCopyNoExtensionsHint(t *testing.T) {
	f := newExtFixture(t)
	_, err := f.run("ext", "copy", "--from", "claude:trabajo", "--to", "codex", "--kind", "rule", "-y")
	mustFail(t, err, "no hay extensiones que copiar", "copysse ext list --account trabajo")
	_, err = f.run("ext", "copy", "--from", "codex", "--to", "claude:trabajo", "--all", "-y")
	mustFail(t, err, "copysse ext list -t codex")
}

func TestExtCopyPartialFailureExplains(t *testing.T) {
	f := newExtFixture(t)
	f.env.FS.Res = &fsplan.Result{Written: []string{"/dst/a"}}
	f.env.FS.Err = errors.New("disco lleno")
	out, err := f.run("ext", "copy", "--from", "claude", "--to", "claude:trabajo", "--kind", "skill", "-y")
	mustFail(t, err, "la instalación no terminó", "disco lleno")
	mustContain(t, out, "falló", "ya instalado: /dst/a")
}

func TestExtCopyNothingToWrite(t *testing.T) {
	f := newExtFixture(t)
	f.claude.Accounts["trabajo"] = []domain.ExtPayload{exttest.Skill("deploy", "d1")}
	out, err := f.run("ext", "copy", "--from", "claude", "--to", "claude:trabajo", "--name", "skill:deploy", "-y")
	if err != nil {
		t.Fatal(err)
	}
	mustContain(t, out, "No se instaló nada", "ya estaba igual")
	if f.applied() != 0 {
		t.Error("escribió algo que ya estaba igual")
	}
}

// Ctrl-C (el contexto del comando cancelado) termina con 130 y sin escribir.
func TestExtCopyInterruptedExits130(t *testing.T) {
	f := newExtFixture(t)
	var out bytes.Buffer
	c := f.cli(&out)
	c.notify = func(ctx context.Context) (context.Context, context.CancelFunc) {
		ctx, cancel := context.WithCancel(ctx)
		cancel()
		return ctx, cancel
	}
	code := c.main([]string{"ext", "copy", "--from", "claude", "--to", "claude:trabajo", "--all", "-y"})
	if code != 130 || !strings.Contains(out.String(), "cancelado") || f.applied() != 0 {
		t.Errorf("código %d, escrito %d\n%s", code, f.applied(), out.String())
	}
}

func TestExtUnknownErrorsExitOne(t *testing.T) {
	f := newExtFixture(t)
	var out bytes.Buffer
	if code := f.cli(&out).main([]string{"ext", "copy", "--all"}); code != 1 || !strings.Contains(out.String(), "error: falta --from") {
		t.Errorf("código %d\n%s", code, out.String())
	}
}
