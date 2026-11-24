package claude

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

func skillWith(name string, files map[string]string) domain.ExtPayload {
	p := domain.ExtPayload{Ext: domain.Extension{Tool: domain.ToolClaude, Kind: domain.ExtSkill, Name: name,
		Key: domain.ExtKey(domain.ExtSkill, name), Origin: domain.OriginUser}}
	for path, data := range files {
		p.Files = append(p.Files, domain.PayloadFile{Path: path, Mode: 0o644, Data: []byte(data)})
	}
	return p
}

// Una carpeta de la skill ya instalada que es un enlace hacia fuera: escribir
// "ref/x.md" la atravesaría y escribiría fuera de la cuenta. No se toca.
func TestExtWriteDoesNotWriteThroughSymlinkedSubdir(t *testing.T) {
	if os.PathSeparator == '\\' {
		t.Skip("sin enlaces simbólicos")
	}
	base := isolate(t)
	b := newAccount(base, "b")
	outside := filepath.Join(base, "ajeno")
	write(t, filepath.Join(outside, "dato.txt"), "no es tuyo")
	write(t, filepath.Join(b.Home, "skills", "s", "SKILL.md"), "---\nname: s\ndescription: d\n---\nviejo\n")
	mustLink(t, outside, filepath.Join(b.Home, "skills", "s", "ref"))
	tool := newTestTool(t, nil)
	p := skillWith("s", map[string]string{"SKILL.md": "---\nname: s\ndescription: d\n---\nnuevo\n", "ref/x.md": "x"})

	plan := planExt(t, tool, b, []domain.ExtPayload{p}, app.ExtInstallRequest{Replace: true})

	it, _ := itemFor(plan, "skill:s")
	if it.Action != app.ExtKeep || len(plan.Install.Ops) != 0 || !strings.Contains(it.Reason, "enlaces simbólicos") {
		t.Errorf("no se escribe a través de una carpeta enlazada: %+v", it)
	}
}

func TestExtWriteRejectsReservedSkillNames(t *testing.T) {
	base := isolate(t)
	b := newAccount(base, "b")
	tool := newTestTool(t, nil)
	for _, name := range []string{".trash", ".TRASH", ".git", ".DS_Store", "synced", "Synced", "anthropic-skills-x", "a/b", `a\b`, "..", "con", "nul.txt"} {
		_, err := tool.PlanExtensionInstall(t.Context(), b, []domain.ExtPayload{skillWith(name, map[string]string{"SKILL.md": "x"})}, app.ExtInstallRequest{})
		if !errors.Is(err, extkit.ErrInvalidName) {
			t.Errorf("skill %q: %v, se esperaba un nombre no válido", name, err)
		}
	}
}

func TestExtWriteHostilePathsInPayload(t *testing.T) {
	base := isolate(t)
	b := newAccount(base, "b")
	tool := newTestTool(t, nil)
	for _, rel := range []string{"../fuera.md", "a/../../x", "/etc/passwd", `a\..\x`, "C:/x", "a//b", "a/\u202eb"} {
		p := skillWith("s", map[string]string{"SKILL.md": "x", rel: "x"})
		if _, err := tool.PlanExtensionInstall(t.Context(), b, []domain.ExtPayload{p}, app.ExtInstallRequest{}); !errors.Is(err, extkit.ErrInvalidName) {
			t.Errorf("ruta %q: %v", rel, err)
		}
	}
}

// Dos nombres que solo se distinguen por mayúsculas o por la forma Unicode
// (é precompuesta y e + acento) son la misma carpeta en macOS y Windows: el
// segundo no puede pisar al primero dentro del mismo lote.
func TestExtWriteCaseAndUnicodeCollisionsInOneBatch(t *testing.T) {
	base := isolate(t)
	b := newAccount(base, "b")
	tool := newTestTool(t, nil)
	pairs := [][2]string{{"Foo", "foo"}, {"caf\u00e9", "cafe\u0301"}}
	for _, pr := range pairs {
		ps := []domain.ExtPayload{skillWith(pr[0], map[string]string{"SKILL.md": "uno"}), skillWith(pr[1], map[string]string{"SKILL.md": "dos"})}
		plan := planExt(t, tool, b, ps, app.ExtInstallRequest{})
		if len(plan.Install.Ops) != 1 {
			t.Errorf("%q y %q: %d escrituras, se esperaba 1", pr[0], pr[1], len(plan.Install.Ops))
		}
	}
}
