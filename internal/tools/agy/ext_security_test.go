package agy

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"copysse/internal/app"
	"copysse/internal/domain"
	"copysse/internal/infra/extkit"
)

func TestExtWriteDoesNotWriteThroughSymlinkedSubdir(t *testing.T) {
	if os.PathSeparator == '\\' {
		t.Skip("sin enlaces simbólicos")
	}
	g := newGem(t)
	outside := filepath.Join(t.TempDir(), "ajeno")
	write(t, filepath.Join(outside, "dato.txt"), "no es tuyo")
	write(t, g.cfg("skills", "s", skillFile), skillMD("s", "vieja"))
	if err := os.Symlink(outside, g.cfg("skills", "s", "ref")); err != nil {
		t.Fatal(err)
	}
	p := foreignPayload(domain.ToolClaude, domain.ExtSkill, "s", pfile(skillFile, skillMD("s", "nueva")), pfile("ref/x.md", "x"))
	pl := plan(t, g, app.ExtInstallRequest{Replace: true}, p)
	it, _ := itemFor(pl, "skill:s")
	if it.Action != app.ExtKeep || len(pl.Install.Ops) != 0 || !strings.Contains(it.Reason, "enlace") {
		t.Errorf("no se escribe a través de una carpeta enlazada: %+v", it)
	}
}

func TestExtWriteRejectsHostileNamesAndPaths(t *testing.T) {
	g := newGem(t)
	for _, name := range []string{"..", "a/b", `a\b`, "con", "nul.txt", "a\u202eb", "synced", "x ", "a\x00b"} {
		p := foreignPayload(domain.ToolClaude, domain.ExtSkill, name, pfile(skillFile, skillMD("x", "d")))
		if _, err := New().PlanExtensionInstall(bg, g.acc, []domain.ExtPayload{p}, app.ExtInstallRequest{}); !errors.Is(err, extkit.ErrInvalidName) {
			t.Errorf("skill %q: %v", name, err)
		}
	}
	for _, rel := range []string{"../x", "/abs", `a\..\x`, "a/../../x"} {
		p := foreignPayload(domain.ToolClaude, domain.ExtSkill, "ok", pfile(skillFile, skillMD("ok", "d")), pfile(rel, "x"))
		if _, err := New().PlanExtensionInstall(bg, g.acc, []domain.ExtPayload{p}, app.ExtInstallRequest{}); !errors.Is(err, extkit.ErrInvalidName) {
			t.Errorf("ruta %q: %v", rel, err)
		}
	}
	for _, name := range []string{"..", "a/b", "con"} {
		for _, kind := range []domain.ExtKind{domain.ExtRule, domain.ExtAgent, domain.ExtCommand} {
			p := foreignPayload(domain.ToolClaude, kind, name, pfile("x.md", "---\ndescription: d\n---\nx\n"))
			if _, err := New().PlanExtensionInstall(bg, g.acc, []domain.ExtPayload{p}, app.ExtInstallRequest{}); !errors.Is(err, extkit.ErrInvalidName) {
				t.Errorf("%s %q: %v", kind, name, err)
			}
		}
	}
}

func TestExtWriteCaseAndUnicodeCollisionsInOneBatch(t *testing.T) {
	g := newGem(t)
	for _, pr := range [][2]string{{"Foo", "foo"}, {"caf\u00e9", "cafe\u0301"}} {
		a := foreignPayload(domain.ToolClaude, domain.ExtSkill, pr[0], pfile(skillFile, skillMD(pr[0], "uno")))
		b := foreignPayload(domain.ToolClaude, domain.ExtSkill, pr[1], pfile(skillFile, skillMD(pr[1], "dos")))
		pl := plan(t, g, app.ExtInstallRequest{}, a, b)
		if len(pl.Install.Ops) != 1 {
			t.Errorf("%q y %q: %d escrituras, se esperaba 1", pr[0], pr[1], len(pl.Install.Ops))
		}
	}
}
