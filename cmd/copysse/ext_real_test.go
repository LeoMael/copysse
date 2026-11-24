package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// writeSkill crea una skill de usuario en la carpeta de una cuenta de Claude.
func writeSkill(t *testing.T, cfg, name, body string) string {
	t.Helper()
	dir := filepath.Join(cfg, "skills", name)
	mustMkdir(t, dir)
	md := "---\nname: " + name + "\ndescription: skill de prueba " + name + "\n---\n" + body + "\n"
	if err := os.WriteFile(filepath.Join(dir, "SKILL.md"), []byte(md), 0o600); err != nil {
		t.Fatal(err)
	}
	return filepath.Join(dir, "SKILL.md")
}

// Con el grafo real (compose) y Claude: listar, comparar, copiar entre
// cuentas con --dry-run, -y y --replace, y exportar e importar un paquete.
func TestExtRealClaudeFlow(t *testing.T) {
	home := sessEnv(t)
	main := filepath.Join(home, ".claude")
	writeSkill(t, main, "revisar", "paso uno")
	writeSkill(t, main, "deploy", "paso dos")
	acc := addAccount(t, "trabajo")
	writeSkill(t, acc.Home, "revisar", "otra versión")
	mustMkdir(t, filepath.Join(main, "skills", "synced"))

	out, err := runOut(t, "ext", "list")
	if err != nil || !strings.Contains(out, "revisar") || !strings.Contains(out, "deploy") || strings.Contains(out, "synced") {
		t.Fatalf("list: %v\n%s", err, out)
	}
	out, err = runOut(t, "ext", "diff", "--accounts", "default,trabajo")
	if err != nil || !strings.Contains(out, "distinta") || !strings.Contains(out, "falta") {
		t.Fatalf("diff: %v\n%s", err, out)
	}

	dst := filepath.Join(acc.Home, "skills", "deploy", "SKILL.md")
	if out, err = runOut(t, "ext", "copy", "--from", "claude", "--to", "claude:trabajo", "--all", "--dry-run"); err != nil {
		t.Fatalf("dry-run: %v\n%s", err, out)
	}
	if _, err := os.Stat(dst); err == nil {
		t.Fatal("--dry-run escribió")
	}
	if out, err = runOut(t, "ext", "copy", "--from", "claude", "--to", "claude:trabajo", "--all"); err == nil {
		t.Fatalf("sin terminal ni -y debía cancelar:\n%s", out)
	}
	if _, err := os.Stat(dst); err == nil {
		t.Fatal("copió sin confirmar")
	}
	if out, err = runOut(t, "ext", "copy", "--from", "claude", "--to", "claude:trabajo", "--all", "-y"); err != nil {
		t.Fatalf("copy: %v\n%s", err, out)
	}
	mustContain(t, out, "Listo: 1 instalada", "1 conservada")
	got, _ := os.ReadFile(filepath.Join(acc.Home, "skills", "revisar", "SKILL.md"))
	if !strings.Contains(string(got), "otra versión") {
		t.Errorf("sin --replace se pisó lo existente:\n%s", got)
	}
	if _, err := os.Stat(dst); err != nil {
		t.Fatalf("no se copió deploy: %v", err)
	}
	if _, err = runOut(t, "ext", "copy", "--from", "claude", "--to", "claude:trabajo", "--name", "skill:revisar", "--replace", "-y"); err != nil {
		t.Fatal(err)
	}
	got, _ = os.ReadFile(filepath.Join(acc.Home, "skills", "revisar", "SKILL.md"))
	if !strings.Contains(string(got), "paso uno") {
		t.Errorf("--replace no reemplazó:\n%s", got)
	}

	pkg := filepath.Join(home, "ext.copysse")
	if out, err = runOut(t, "ext", "export", "--from", "claude", "--all", "-o", pkg, "-y"); err != nil {
		t.Fatalf("export: %v\n%s", err, out)
	}
	if fi, err := os.Stat(pkg); err != nil || fi.Mode().Perm() != 0o600 {
		t.Fatalf("paquete: %v %v", fi, err)
	}
	other := addAccount(t, "otra")
	if out, err = runOut(t, "ext", "import", pkg, "--to", "claude:otra", "--name", "skill:deploy", "-y"); err != nil {
		t.Fatalf("import: %v\n%s", err, out)
	}
	if _, err := os.Stat(filepath.Join(other.Home, "skills", "deploy", "SKILL.md")); err != nil {
		t.Errorf("no se importó: %v", err)
	}
	if _, err := os.Stat(filepath.Join(other.Home, "skills", "revisar")); err == nil {
		t.Error("importó lo que no se pidió")
	}
	if _, err := runOut(t, "ext", "import", pkg, "--to", "claude:otra", "-y", "--kind", "rule"); err == nil {
		t.Error("import sin lo pedido debía fallar")
	}
}

func TestExtRealUnsupportedAndUnknown(t *testing.T) {
	sessEnv(t)
	for _, args := range [][]string{
		{"ext", "list", "-t", "opencode"},
		{"ext", "copy", "--from", "claude", "--to", "opencode", "--all", "-y"},
		{"ext", "list", "--account", "nada"},
		{"ext", "import", "no-existe.copysse", "-y"},
	} {
		if out, err := runOut(t, args...); err == nil {
			t.Errorf("%v sin error:\n%s", args, out)
		}
	}
}
