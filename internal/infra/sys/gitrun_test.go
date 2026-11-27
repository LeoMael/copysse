package sys

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"testing"
	"time"
)

func TestFilterOverrides(t *testing.T) {
	out := "filter.lfs.clean\x00filter.lfs.smudge\x00filter.a.b=c.process\x00filter.\x00core.x\x00"
	want := [][2]string{
		{"filter.lfs.clean", ""}, {"filter.lfs.smudge", ""}, {"filter.lfs.process", ""}, {"filter.lfs.required", "false"},
		{"filter.a.b=c.clean", ""}, {"filter.a.b=c.smudge", ""}, {"filter.a.b=c.process", ""}, {"filter.a.b=c.required", "false"},
	}
	if got := filterOverrides(out); !reflect.DeepEqual(got, want) {
		t.Fatalf("filterOverrides:\n%v\nesperaba:\n%v", got, want)
	}
	if got := filterOverrides(""); len(got) != 0 {
		t.Fatalf("vacío: %v", got)
	}
}

func TestGitEnv(t *testing.T) {
	t.Setenv("GIT_CONFIG_COUNT", "1")
	t.Setenv("GIT_CONFIG_KEY_0", "core.fsmonitor")
	t.Setenv("GIT_CONFIG_VALUE_0", "evil")
	t.Setenv("GIT_GLOB_PATHSPECS", "1")
	t.Setenv("GIT_LITERAL_PATHSPECS", "0")
	env := strings.Join(gitEnv([][2]string{{"filter.x.clean", ""}}), "\n")
	if strings.Contains(env, "GIT_GLOB_PATHSPECS") || strings.Contains(env, "GIT_LITERAL_PATHSPECS=0") {
		t.Error("se heredó la forma de leer las rutas")
	}
	for _, w := range []string{"GIT_OPTIONAL_LOCKS=0", "GIT_TERMINAL_PROMPT=0", "GIT_CONFIG_COUNT=1",
		"GIT_CONFIG_KEY_0=filter.x.clean", "GIT_CONFIG_VALUE_0=", "GIT_LITERAL_PATHSPECS=1"} {
		if !strings.Contains(env, w+"\n") && !strings.HasSuffix(env, w) {
			t.Errorf("falta %q", w)
		}
	}
	if strings.Contains(env, "evil") {
		t.Error("se heredó una anulación de configuración del entorno")
	}
}

// hostileRepo crea un repo cuya configuración ejecuta órdenes desde
// core.fsmonitor, un hook post-index-change y un filtro (clean y process)
// con un archivo "racy" (mtime no anterior al índice). Devuelve el repo y la
// carpeta donde aparecerían las marcas.
func hostileRepo(t *testing.T) (string, string) {
	t.Helper()
	repo := newRepo(t)
	marks := t.TempDir()
	mark := func(n string) string { return "touch '" + filepath.Join(marks, n) + "'" }
	hooks := filepath.Join(repo, ".git", "evilhooks")
	os.MkdirAll(hooks, 0o755)
	os.WriteFile(filepath.Join(hooks, "post-index-change"), []byte("#!/bin/sh\n"+mark("HOOK")+"\n"), 0o755)
	runGit(t, repo, "config", "core.fsmonitor", mark("FSMONITOR")+"; false")
	runGit(t, repo, "config", "core.hooksPath", hooks)
	runGit(t, repo, "config", "core.untrackedCache", "true")
	runGit(t, repo, "config", "filter.ev.il.clean", mark("CLEAN")+"; cat")
	runGit(t, repo, "config", "filter.ev.il.process", mark("PROCESS"))
	runGit(t, repo, "config", "filter.ev.il.required", "true")
	os.WriteFile(filepath.Join(repo, ".git", "info", "attributes"), []byte("* filter=ev.il\n"), 0o644)
	return repo, marks
}

// makeRacy deja el índice más viejo que a.txt, para que git compare su
// contenido (y aplique el filtro).
func makeRacy(t *testing.T, repo string) {
	t.Helper()
	old := time.Now().Add(-time.Hour)
	os.Chtimes(filepath.Join(repo, ".git", "index"), old, old)
	now := time.Now()
	os.Chtimes(filepath.Join(repo, "a.txt"), now, now)
}

func listMarks(t *testing.T, dir string) []string {
	t.Helper()
	es, _ := os.ReadDir(dir)
	var names []string
	for _, e := range es {
		names = append(names, e.Name())
	}
	return names
}

// TestGitHostileConfig: un .git/config hostil no ejecuta nada con sys.Git.
func TestGitHostileConfig(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git no está instalado")
	}
	if runtime.GOOS == "windows" {
		t.Skip("órdenes de sh en la configuración de prueba")
	}
	t.Setenv("GIT_CONFIG_GLOBAL", os.DevNull)
	t.Setenv("GIT_CONFIG_NOSYSTEM", "1")
	repo, marks := hostileRepo(t)

	// Control: sin endurecer, git status sí ejecuta la configuración.
	makeRacy(t, repo)
	exec.Command("git", "-C", repo, "status", "--porcelain").Run()
	if len(listMarks(t, marks)) == 0 {
		t.Skip("esta versión de git no ejecuta la configuración de prueba; la prueba no sirve")
	}
	for _, m := range listMarks(t, marks) {
		os.Remove(filepath.Join(marks, m))
	}

	makeRacy(t, repo)
	g := Git(context.Background(), repo)
	if g == nil || realPath(t, g.TopLevel) != repo {
		t.Fatalf("Git: %+v", g)
	}
	if m := listMarks(t, marks); len(m) != 0 {
		t.Fatalf("la configuración del repo ejecutó órdenes: %v", m)
	}
}
