package bundle

import (
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"testing"
	"time"

	"copysse/internal/app"
	"copysse/internal/domain"
)

func testIO(t *testing.T) IO {
	return IO{Version: "1.2.3", TempDir: t.TempDir(), Hostname: func() string { return "pc" },
		Home: func() (string, error) { return "/home/u", nil }}
}

func appManifest() app.Manifest {
	return app.Manifest{
		CreatedAt: time.Date(2026, 11, 13, 10, 0, 0, 0, time.UTC),
		Tool:      domain.ToolClaude, ToolVersion: "2.1.0",
		Project: domain.Project{Cwd: "/home/u/repo/sub", Root: "/home/u/repo",
			Git: &domain.GitInfo{Root: "/home/u/repo", TopLevel: "/home/u/repo", Branch: "main", Head: "abc", Dirty: true, Unpushed: -1}},
		Sessions: []domain.Session{
			{Tool: domain.ToolClaude, ID: "s1", Title: "uno", FirstPrompt: "hola", Size: 10, Versions: []string{"2.1.0"},
				Cwd: "/home/u/repo", Extra: map[string]string{ExtraCwds: "/home/u/repo\n/home/u/repo/sub",
					ExtraAccountUUID: "uuid-1", ExtraProjectDir: "-home-u-repo"}},
			{Tool: domain.ToolClaude, ID: "s2", Cwd: "/home/u/repo"},
		},
		WithMemory: true, WithCheckpoints: true,
	}
}

func TestIORoundTrip(t *testing.T) {
	src := t.TempDir()
	writeFile(t, filepath.Join(src, "s1.jsonl"), "{\"a\":1}\n{\"b\":")
	writeFile(t, filepath.Join(src, "mem", "MEMORY.md"), "# m\n")
	writeFile(t, filepath.Join(src, "mem", "x.jsonl"), "{}\nparcial")
	b := testIO(t)
	dst := filepath.Join(t.TempDir(), "p.copysse")
	entries := []app.ExportEntry{
		{Src: filepath.Join(src, "s1.jsonl"), Dst: "claude/session/s1.jsonl", CutPartialLine: true},
		{Src: filepath.Join(src, "mem"), Dst: "claude/memory"},
	}
	info, err := b.Write(context.Background(), dst, appManifest(), entries)
	if err != nil {
		t.Fatal(err)
	}
	fi, _ := os.Stat(dst)
	if info.Size != fi.Size() || info.Path != dst || len(info.Manifest.Files) != 3 || info.Manifest.Format != 1 ||
		info.Manifest.CopysseVersion != "1.2.3" || info.Manifest.Source != (app.SourceHost{OS: runtime.GOOS, Hostname: "pc", Home: "/home/u"}) {
		t.Fatalf("info = %+v", info)
	}
	x, err := b.Extract(context.Background(), dst)
	if err != nil {
		t.Fatal(err)
	}
	defer x.Close()
	got := x.Manifest()
	want := appManifest()
	want.Format, want.CopysseVersion, want.Source, want.Files = 1, "1.2.3", info.Manifest.Source, info.Manifest.Files
	// La segunda sesión recibe la carpeta de proyecto y su cwd como lista.
	want.Sessions[1].Extra = map[string]string{ExtraCwds: "/home/u/repo", ExtraProjectDir: "-home-u-repo"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("manifiesto:\n%+v\nesperaba:\n%+v", got, want)
	}
	checkOpen(t, x, "claude/session/s1.jsonl", "{\"a\":1}\n")
	checkOpen(t, x, "claude/memory/x.jsonl", "{}\n")
	for _, bad := range []string{"../x", "/etc/passwd", ManifestName, `a\b`} {
		if rc, err := x.Open(bad); err == nil {
			rc.Close()
			t.Errorf("Open(%q) aceptado", bad)
		}
	}
	root := x.Root()
	if err := x.Close(); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(root); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("Close no borró %s", root)
	}
}

func checkOpen(t *testing.T, x app.BundleView, p, want string) {
	t.Helper()
	rc, err := x.Open(p)
	if err != nil {
		t.Fatal(err)
	}
	defer rc.Close()
	b, _ := io.ReadAll(rc)
	if string(b) != want {
		t.Errorf("%s = %q, se esperaba %q", p, b, want)
	}
}

// Un paquete con el manifiesto que escribían las versiones anteriores (todos
// los campos del formato 1) se abre y se traduce igual.
func TestIOOldFormat(t *testing.T) {
	old := `{"format":1,"copysse_version":"0.9.0","created_at":"2026-01-02T03:04:05Z",` +
		`"source":{"os":"windows","hostname":"viejo","home":"C:\\Users\\u"},"tool":"claude","tool_version":"2.0.1",` +
		`"project":{"cwd":"C:\\r","root":"C:\\r","encoded":"C--r","git":{"is_repo":true,"root":"C:\\r","branch":"dev","dirty":false,"unpushed":2}},` +
		`"sessions":[{"id":"abc","title":"t","size":4,"cwds":["C:\\r"],"account_uuid":"u1"}],` +
		`"with_memory":false,"with_checkpoints":true,` +
		`"files":[{"path":"claude/session/abc.jsonl","size":4,"sha256":"` + sha([]byte("{}\n\n")) + `","mode":384}]}`
	p := writeTar(t, []entry{{name: "claude/session/abc.jsonl", data: "{}\n\n"}, {name: ManifestName, data: old}})
	x, err := testIO(t).Extract(context.Background(), p)
	if err != nil {
		t.Fatal(err)
	}
	defer x.Close()
	m := x.Manifest()
	s := m.Sessions[0]
	if m.Tool != domain.ToolClaude || m.Source.OS != "windows" || m.Project.Git == nil || m.Project.Git.Unpushed != 2 ||
		!m.WithCheckpoints || m.CreatedAt.Year() != 2026 || s.Tool != domain.ToolClaude || s.Cwd != `C:\r` ||
		s.Extra[ExtraAccountUUID] != "u1" || s.Extra[ExtraProjectDir] != "C--r" || len(m.Files) != 1 || m.Files[0].Mode != 0o600 {
		t.Fatalf("manifiesto antiguo: %+v", m)
	}
	// Ida y vuelta: el formato en disco no cambia.
	if d := toDisk(m); d.Project.Encoded != "C--r" || !reflect.DeepEqual(d.Sessions[0].Cwds, []string{`C:\r`}) ||
		d.Sessions[0].AccountUUID != "u1" || d.Project.Git == nil || !d.Project.Git.IsRepo {
		t.Fatalf("toDisk: %+v", d)
	}
	// Un git con is_repo=false equivale a sin repo.
	if g := gitFromDisk(&diskGit{IsRepo: false, Branch: "x"}); g != nil {
		t.Errorf("is_repo=false: %+v", g)
	}
}

func TestIOExtractFailureCleansUp(t *testing.T) {
	b := testIO(t)
	b.MaxBytes = 3
	p := writeTar(t, []entry{{name: "a.txt", data: "hola"}, {name: ManifestName, data: manifestFor(t, 1, map[string]string{"a.txt": "hola"})}})
	if _, err := b.Extract(context.Background(), p); err == nil || !strings.Contains(err.Error(), "descomprimido") {
		t.Fatalf("err = %v", err)
	}
	if ents, _ := os.ReadDir(b.TempDir); len(ents) != 0 {
		t.Errorf("quedó la carpeta temporal: %v", ents)
	}
	b.MaxBytes, b.MaxEntries = 0, 1
	if _, err := b.Extract(context.Background(), p); err == nil || !strings.Contains(err.Error(), "demasiadas entradas") {
		t.Fatalf("entradas: err = %v", err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := b.Extract(ctx, p); err == nil {
		t.Error("contexto cancelado sin error")
	}
}

func TestIOWriteFailures(t *testing.T) {
	b := testIO(t)
	dir := t.TempDir()
	dst := filepath.Join(dir, "p.copysse")
	bad := []app.ExportEntry{{Src: filepath.Join(dir, "no-existe"), Dst: "x"}}
	if _, err := b.Write(context.Background(), dst, appManifest(), bad); err == nil {
		t.Fatal("entrada inexistente sin error")
	}
	if _, err := os.Stat(dst); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("quedó el paquete a medias: %v", err)
	}
	writeFile(t, filepath.Join(dir, "f"), "x")
	for _, e := range []app.ExportEntry{{Src: filepath.Join(dir, "f"), Dst: "../x"}, {Src: dir, Dst: "a/../b"}} {
		if _, err := b.Write(context.Background(), dst, appManifest(), []app.ExportEntry{e}); err == nil {
			t.Errorf("ruta %q aceptada", e.Dst)
		}
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := b.Write(ctx, dst, appManifest(), []app.ExportEntry{{Src: filepath.Join(dir, "f"), Dst: "f"}}); err == nil {
		t.Error("contexto cancelado sin error")
	}
	writeFile(t, dst, "previo")
	if _, err := b.Write(context.Background(), dst, appManifest(), nil); !errors.Is(err, os.ErrExist) {
		t.Errorf("destino existente: %v", err)
	}
	if readFile(t, dst) != "previo" {
		t.Error("pisó el destino existente")
	}
}

func TestIODefaults(t *testing.T) {
	var b IO
	if mb, me := b.limits(); mb != DefaultMaxBytes || me != DefaultMaxEntries {
		t.Errorf("límites: %d %d", mb, me)
	}
	h, _ := os.Hostname()
	if b.hostname() != h {
		t.Error("hostname por defecto")
	}
	home, _ := os.UserHomeDir()
	if b.home() != home {
		t.Error("home por defecto")
	}
}

// Entradas en línea (Data): se añaden con permisos 0600 y CutPartialLine
// también se aplica; Src y Data a la vez, o ninguno, es un error.
func TestIOWriteInlineData(t *testing.T) {
	ctx := context.Background()
	b := testIO(t)
	dst := filepath.Join(t.TempDir(), "inline.copysse")
	entries := []app.ExportEntry{
		{Dst: "x/indice.json", Data: []byte(`{"a":1}`)},
		{Dst: "x/s.jsonl", Data: []byte("{\"a\":1}\n{\"b\":"), CutPartialLine: true},
		{Dst: "x/vacio", Data: []byte{}},
	}
	info, err := b.Write(ctx, dst, appManifest(), entries)
	if err != nil {
		t.Fatal(err)
	}
	if len(info.Manifest.Files) != 3 || info.Manifest.Files[0].Mode != 0o600 {
		t.Fatalf("archivos: %+v", info.Manifest.Files)
	}
	ex, err := b.Extract(ctx, dst)
	if err != nil {
		t.Fatal(err)
	}
	defer ex.Close()
	for name, want := range map[string]string{"x/indice.json": `{"a":1}`, "x/s.jsonl": "{\"a\":1}\n", "x/vacio": ""} {
		r, err := ex.Open(name)
		if err != nil {
			t.Fatal(err)
		}
		got, _ := io.ReadAll(r)
		r.Close()
		if string(got) != want {
			t.Errorf("%s = %q, se esperaba %q", name, got, want)
		}
	}
	src := filepath.Join(t.TempDir(), "f")
	os.WriteFile(src, []byte("x"), 0o600)
	for i, e := range []app.ExportEntry{{Dst: "a", Src: src, Data: []byte("y")}, {Dst: "a"}} {
		bad := filepath.Join(t.TempDir(), "malo.copysse")
		if _, err := b.Write(ctx, bad, appManifest(), []app.ExportEntry{e}); err == nil {
			t.Errorf("caso %d aceptado", i)
		}
		if _, err := os.Stat(bad); !errors.Is(err, os.ErrNotExist) {
			t.Errorf("caso %d: quedó el paquete a medias", i)
		}
	}
}

// Con $HOME enlazado (Fedora Atomic: /home → /var/home) el manifiesto
// guarda la ruta física, como las carpetas de proyecto; LocalHost resuelve
// los enlaces del destino.
func TestIOHomeSymlinked(t *testing.T) {
	base := t.TempDir()
	real := filepath.Join(base, "var", "home", "u")
	if err := os.MkdirAll(filepath.Join(real, "repo"), 0o700); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(base, "home")
	if err := os.Symlink(filepath.Join(base, "var", "home"), link); err != nil {
		t.Skip(err)
	}
	realBase, err := filepath.EvalSymlinks(base)
	if err != nil {
		t.Fatal(err)
	}
	want := filepath.Join(realBase, "var", "home", "u")
	b := IO{TempDir: t.TempDir(), Hostname: func() string { return "pc" },
		Home: func() (string, error) { return filepath.Join(link, "u"), nil }}
	info, err := b.Write(context.Background(), filepath.Join(t.TempDir(), "p.copysse"), appManifest(),
		[]app.ExportEntry{{Dst: "a", Data: []byte("x")}})
	if err != nil {
		t.Fatal(err)
	}
	if info.Manifest.Source.Home != want {
		t.Errorf("Source.Home = %q, quiero %q", info.Manifest.Source.Home, want)
	}
	var host app.LocalHost = b
	if h, _ := host.HostHome(); h != filepath.Join(link, "u") {
		t.Errorf("HostHome = %q", h)
	}
	if p, err := host.RealPath(filepath.Join(link, "u", "repo", "nuevo")); err != nil || p != filepath.Join(want, "repo", "nuevo") {
		t.Errorf("RealPath = %q, %v", p, err)
	}
}
