package claude

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"copysse/internal/domain"
)

// --copy skills no lleva la caché de claude.ai (skills/synced) ni su papelera
// (skills/.trash); sí las skills del usuario, aunque dentro tengan carpetas
// con esos nombres.
func TestProvisionSkillsExcludesSyncedAndTrash(t *testing.T) {
	home := sandbox(t)
	src := filepath.Join(home, ".claude")
	writeMode(t, filepath.Join(src, "skills", "s1", "SKILL.md"), "skill\n", 0o644)
	writeMode(t, filepath.Join(src, "skills", "s1", "synced", "dato.txt"), "mío\n", 0o644)
	writeMode(t, filepath.Join(src, "skills", "synced", "b_u", "docs", "SKILL.md"), "nube\n", 0o644)
	writeMode(t, filepath.Join(src, "skills", "synced", "b_u", "manifest.json"), "{}\n", 0o644)
	writeMode(t, filepath.Join(src, "skills", ".trash", "vieja", "SKILL.md"), "papelera\n", 0o644)
	writeMode(t, filepath.Join(src, "hooks", "synced", "h.sh"), "#!/bin/sh\n", 0o755)
	to := acc(home, "nueva")

	provision(t, acc(home, "default"), to, []string{"skills", "hooks"})

	for _, p := range []string{"skills/s1/SKILL.md", "skills/s1/synced/dato.txt", "hooks/synced/h.sh"} {
		if _, err := os.Stat(filepath.Join(to.Home, filepath.FromSlash(p))); err != nil {
			t.Errorf("debería copiarse %s: %v", p, err)
		}
	}
	for _, p := range []string{"skills/synced", "skills/.trash"} {
		if _, err := os.Lstat(filepath.Join(to.Home, filepath.FromSlash(p))); err == nil {
			t.Errorf("%s no debe copiarse", p)
		}
	}
}

// Una carpeta synced que es un enlace simbólico tampoco se copia.
func TestProvisionSkillsExcludesSyncedSymlink(t *testing.T) {
	if testing.Short() || os.PathSeparator == '\\' {
		t.Skip("sin enlaces simbólicos")
	}
	home := sandbox(t)
	src := filepath.Join(home, ".claude")
	writeMode(t, filepath.Join(src, "skills", "s1", "SKILL.md"), "skill\n", 0o644)
	writeMode(t, filepath.Join(home, "otro", "docs", "SKILL.md"), "nube\n", 0o644)
	if err := os.Symlink(filepath.Join(home, "otro"), filepath.Join(src, "skills", "synced")); err != nil {
		t.Skipf("no se pueden crear enlaces: %v", err)
	}
	to := acc(home, "nueva")

	pp := provision(t, acc(home, "default"), to, []string{"skills"})

	if _, err := os.Lstat(filepath.Join(to.Home, "skills", "synced")); err == nil {
		t.Error("skills/synced (enlace) no debe copiarse")
	}
	if len(pp.Warnings) != 0 {
		t.Errorf("no debería avisar de nada: %v", pp.Warnings)
	}
}

// Una skill que es también un plugin se copia (es entre cuentas propias), pero
// se avisa.
func TestProvisionSkillsWarnsPlugins(t *testing.T) {
	home := sandbox(t)
	src := filepath.Join(home, ".claude")
	writeMode(t, filepath.Join(src, "skills", "s1", "SKILL.md"), "skill\n", 0o644)
	writeMode(t, filepath.Join(src, "skills", "plug", ".claude-plugin", "plugin.json"), "{}\n", 0o644)
	to := acc(home, "nueva")

	pp := provision(t, acc(home, "default"), to, []string{"skills"})

	if len(pp.Warnings) != 1 || pp.Warnings[0].Code != domain.WarnExtPlugin || !strings.Contains(pp.Warnings[0].Text, "plug") {
		t.Errorf("%v", pp.Warnings)
	}
	if _, err := os.Stat(filepath.Join(to.Home, "skills", "plug", ".claude-plugin", "plugin.json")); err != nil {
		t.Error(err)
	}
}
