package agy

import (
	"errors"
	"io"
	"os"
	"path/filepath"
	"testing"

	"copysse/internal/app"
	"copysse/internal/domain"
)

func TestImportNew(t *testing.T) {
	src := account(fakeStore(t, "/p", "/p"))
	before := snapshot(t, filepath.Join(src.Home, "antigravity-cli"))
	b := exportBundle(t, src, id1, id2)
	dst := emptyAccount(t)
	p, err := New().PlanImport(bg, dst, b, app.ImportRequest{})
	if err != nil {
		t.Fatal(err)
	}
	if len(p.Summary.Sessions) != 2 || len(p.Summary.Replace) != 0 || p.Warnings[0].Code != domain.WarnExperimental ||
		len(p.Confirmations) != 1 || p.Confirmations[0].ID != domain.ConfirmExperimental || !p.Confirmations[0].Danger {
		t.Fatalf("plan = %+v", p)
	}
	if len(snapshot(t, filepath.Join(dst.Home, "antigravity-cli"))) != 0 {
		t.Fatal("PlanImport escribió algo")
	}
	r, _ := apply(t, p)
	if len(r.MovedToBackup) != 0 {
		t.Fatalf("no había nada que respaldar: %+v", r)
	}
	got := snapshot(t, filepath.Join(dst.Home, "antigravity-cli"))
	for _, k := range []string{
		"conversations/" + id1 + ".db", "conversations/" + id2 + ".db-wal",
		"brain/" + id1 + "/scratch/notas.md", "annotations/" + id1 + ".pbtxt",
	} {
		if got[k] != before[k] {
			t.Fatalf("%s: %q, quiero %q", k, got[k], before[k])
		}
	}
	if len(got) != 6 {
		t.Fatalf("se escribieron %d archivos: %v", len(got), got)
	}
	if fi, _ := os.Stat(filepath.Join(filepath.Join(dst.Home, "antigravity-cli"), "conversations", id1+".db")); fi.Mode().Perm() != 0o600 {
		t.Fatalf("permisos: %v", fi.Mode().Perm())
	}
	if _, err := New().PlanImport(bg, dst, b, app.ImportRequest{}); !errors.Is(err, ErrExists) {
		t.Fatalf("reimportar sin --force: %v", err)
	}
}

func TestImportKeepsExisting(t *testing.T) {
	b := exportBundle(t, account(fakeStore(t, "/p", "/p")), id1, id2)
	dst := emptyAccount(t)
	write(t, filepath.Join(filepath.Join(dst.Home, "antigravity-cli"), "brain", id1, "local.md"), "local")
	p, err := New().PlanImport(bg, dst, b, app.ImportRequest{})
	if err != nil {
		t.Fatal(err)
	}
	if len(p.Summary.Sessions) != 1 || p.Summary.Sessions[0].ID != id2 || len(p.Warnings) != 2 ||
		p.Warnings[1].Code != domain.WarnPartial {
		t.Fatalf("plan = %+v", p)
	}
	apply(t, p)
	got := snapshot(t, filepath.Join(dst.Home, "antigravity-cli"))
	if _, ok := got["conversations/"+id1+".db"]; ok || got["brain/"+id1+"/local.md"] != "local" {
		t.Fatalf("tocó la conversación existente: %v", got)
	}
	if _, ok := got["conversations/"+id2+".db"]; !ok {
		t.Fatalf("no instaló la nueva: %v", got)
	}
}

func TestImportForceReplaces(t *testing.T) {
	b := exportBundle(t, account(fakeStore(t, "/p", "/p")), id1)
	dst := emptyAccount(t)
	db := filepath.Join(filepath.Join(dst.Home, "antigravity-cli"), "conversations", id1+".db")
	write(t, db, "versión local")
	write(t, db+"-wal", "wal local")
	write(t, db+"-shm", "shm local")
	write(t, filepath.Join(filepath.Join(dst.Home, "antigravity-cli"), "brain", id1, "viejo.md"), "viejo")
	write(t, filepath.Join(filepath.Join(dst.Home, "antigravity-cli"), "annotations", id1+".extra"), "anot local")
	p, err := New().PlanImport(bg, dst, b, app.ImportRequest{Force: true})
	if err != nil {
		t.Fatal(err)
	}
	if len(p.Summary.Replace) != 1 || len(p.Confirmations) != 2 || p.Confirmations[1].ID != domain.ConfirmReplace {
		t.Fatalf("plan = %+v", p)
	}
	r, backup := apply(t, p)
	got := snapshot(t, filepath.Join(dst.Home, "antigravity-cli"))
	if got["conversations/"+id1+".db"] != "SQLite format 3\x00 uno" {
		t.Fatalf("no sustituyó la base: %q", got["conversations/"+id1+".db"])
	}
	for _, k := range []string{"conversations/" + id1 + ".db-wal", "conversations/" + id1 + ".db-shm", "annotations/" + id1 + ".extra"} {
		if _, ok := got[k]; ok {
			t.Fatalf("%s debe apartarse al respaldo: %v", k, got)
		}
	}
	if _, ok := got["brain/"+id1+"/viejo.md"]; ok || got["brain/"+id1+"/plan.md"] != "plan!" {
		t.Fatalf("brain se sustituye entera: %v", got)
	}
	saved := snapshot(t, backup)
	n := 0
	for _, v := range saved {
		if v == "versión local" || v == "wal local" || v == "shm local" || v == "viejo" || v == "anot local" {
			n++
		}
	}
	if n != 5 || len(r.MovedToBackup) == 0 {
		t.Fatalf("respaldo incompleto: %v (%+v)", saved, r)
	}
}

// bundleView es un app.BundleView en memoria.
type bundleView struct {
	root string
	m    app.Manifest
}

func (b bundleView) Manifest() app.Manifest { return b.m }
func (b bundleView) Root() string           { return b.root }
func (b bundleView) Open(p string) (io.ReadCloser, error) {
	return os.Open(filepath.Join(b.root, filepath.FromSlash(p)))
}

func manifest(tool domain.ToolID, ids []string, paths ...string) app.Manifest {
	m := app.Manifest{Tool: tool}
	for _, id := range ids {
		m.Sessions = append(m.Sessions, domain.Session{ID: id})
	}
	for _, p := range paths {
		m.Files = append(m.Files, app.BundleFile{Path: p})
	}
	return m
}

func TestImportRejectsBadBundles(t *testing.T) {
	db := "agy/conversations/" + id1 + ".db"
	one := []string{id1}
	cases := map[string]app.Manifest{
		"ID raro":       manifest(domain.ToolAgy, []string{"../../x"}, db),
		"sin sesiones":  manifest(domain.ToolAgy, nil, db),
		"sin base":      manifest(domain.ToolAgy, one, "agy/brain/"+id1+"/a"),
		"ruta ajena":    manifest(domain.ToolAgy, one, db, "agy/settings.json"),
		"fuera de agy/": manifest(domain.ToolAgy, one, db, "evil.txt"),
		"id no listado": manifest(domain.ToolAgy, one, db, "agy/brain/"+id2+"/a"),
		"shm":           manifest(domain.ToolAgy, one, db, db+"-shm"),
		"brain sin id/": manifest(domain.ToolAgy, one, db, "agy/brain/"+id1),
		"brain con ..":  manifest(domain.ToolAgy, one, db, "agy/brain/"+id1+"/../x"),
	}
	for name, m := range cases {
		dst := emptyAccount(t)
		if _, err := New().PlanImport(bg, dst, bundleView{t.TempDir(), m}, app.ImportRequest{}); err == nil {
			t.Errorf("%s: aceptado", name)
		}
	}
	noDir := account(filepath.Join(t.TempDir(), "antigravity-cli"))
	if _, err := New().PlanImport(bg, noDir, bundleView{t.TempDir(), manifest(domain.ToolAgy, one, db)}, app.ImportRequest{}); !errors.Is(err, ErrNoDir) {
		t.Errorf("sin carpeta de agy: %v", err)
	}
}

// El aviso de otro sistema lo añade app (domain.WarnCrossOS): el adaptador
// no lo repite.
func TestImportNoOwnOSWarning(t *testing.T) {
	b := exportBundle(t, account(fakeStore(t, "/p", "/p")), id1)
	m := b.Manifest()
	m.Source.OS = "plan9"
	p, err := New().PlanImport(bg, emptyAccount(t), bundleView{b.Root(), m}, app.ImportRequest{})
	if err != nil {
		t.Fatal(err)
	}
	for _, w := range p.Warnings {
		if w.Code == domain.WarnPathUnmapped || w.Code == domain.WarnCrossOS {
			t.Fatalf("avisos = %+v", p.Warnings)
		}
	}
}
