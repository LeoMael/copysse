package gitsnap

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"copysse/internal/domain"
)

const testID = "h-20261124-1830-9f2e"

func git(t *testing.T, dir string, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", append([]string{"-C", dir, "-c", "user.name=yo", "-c", "user.email=yo@pc"}, args...)...)
	cmd.Env = append(os.Environ(), "GIT_CONFIG_NOSYSTEM=1", "HOME="+t.TempDir())
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v: %v %s", args, err, out)
	}
	return strings.TrimSpace(string(out))
}

func write(t *testing.T, p, s string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(s), 0o644); err != nil {
		t.Fatal(err)
	}
}

func read(t *testing.T, p string) string {
	t.Helper()
	b, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// project es un repo con un commit, un cambio sin commit, un archivo sin
// seguimiento, un ignorado y un .env sin seguimiento ni ignorar.
func project(t *testing.T) string {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("sin git")
	}
	root := t.TempDir()
	git(t, root, "init", "-q")
	write(t, filepath.Join(root, "a.txt"), "uno\ndos\ntres\n")
	write(t, filepath.Join(root, "b.txt"), "be\n")
	write(t, filepath.Join(root, ".gitignore"), "node_modules/\n")
	git(t, root, "add", "-A")
	git(t, root, "commit", "-qm", "inicio")
	write(t, filepath.Join(root, "b.txt"), "be cambiado\n")
	write(t, filepath.Join(root, "nuevo.txt"), "sin seguimiento\n")
	write(t, filepath.Join(root, "node_modules", "x.js"), "ignorado\n")
	write(t, filepath.Join(root, ".env"), "TOKEN=secreto\n")
	return root
}

// TestGitRoundTrip (aceptación §11 fase 3): la foto lleva lo que no tiene
// commit y los archivos sin seguimiento, no los ignorados ni el .env; el
// índice y la rama del usuario no cambian; cambios en los dos lados dan
// conflictos con marcas y el respaldo antes-de-volver existe.
func TestGitRoundTrip(t *testing.T) {
	ctx := context.Background()
	root := project(t)
	head, idx := git(t, root, "rev-parse", "HEAD"), read(t, filepath.Join(root, ".git", "index"))
	branch := git(t, root, "rev-parse", "--abbrev-ref", "HEAD")
	f, err := Snapshots{}.Inspect(ctx, root)
	if err != nil || !f.Git || f.Dirty < 2 || len(f.Ignored) != 1 || f.Ignored[0] != ".env" {
		t.Fatalf("inspect: %+v %v", f, err)
	}
	snap, err := Snapshots{}.Take(ctx, root, testID, domain.SnapshotGit)
	if err != nil {
		t.Fatal(err)
	}
	files := git(t, root, "ls-tree", "-r", "--name-only", snap.Commit)
	if !strings.Contains(files, "nuevo.txt") || strings.Contains(files, "node_modules") || strings.Contains(files, ".env") {
		t.Fatalf("la foto lleva: %s", files)
	}
	if git(t, root, "rev-parse", "HEAD") != head || read(t, filepath.Join(root, ".git", "index")) != idx ||
		git(t, root, "rev-parse", "--abbrev-ref", "HEAD") != branch {
		t.Fatal("la foto cambió HEAD, la rama o el índice del usuario")
	}
	bundle := filepath.Join(t.TempDir(), "s.bundle")
	if err := (Snapshots{}).Write(ctx, root, testID, *snap, bundle); err != nil {
		t.Fatal(err)
	}
	work := serverSide(t, bundle, *snap)
	backFile := filepath.Join(t.TempDir(), "b.bundle")
	back, err := Snapshots{}.Pack(ctx, work, backFile)
	if err != nil {
		t.Fatal(err)
	}
	write(t, filepath.Join(root, "a.txt"), "uno\nAQUÍ\ntres\n")
	res, plan, err := Snapshots{}.Merge(ctx, root, testID, *snap, *back, backFile)
	if err != nil || plan != nil {
		t.Fatalf("merge: %v %v", plan, err)
	}
	if len(res.Conflicts) != 1 || res.Conflicts[0] != "a.txt" || !strings.Contains(read(t, filepath.Join(root, "a.txt")), "<<<<<<<") {
		t.Fatalf("conflictos: %+v\n%s", res, read(t, filepath.Join(root, "a.txt")))
	}
	if read(t, filepath.Join(root, "c.txt")) != "del servidor\n" || fileExists(filepath.Join(root, "nuevo.txt")) {
		t.Fatalf("no se aplicó lo del servidor (añadido y borrado): %+v", res)
	}
	if read(t, filepath.Join(root, ".env")) != "TOKEN=secreto\n" {
		t.Fatal("el .env de aquí cambió")
	}
	git(t, root, "rev-parse", "--verify", res.Backup)
	git(t, root, "rev-parse", "--verify", res.Branch)
	if git(t, root, "rev-parse", "HEAD") != head || git(t, root, "rev-parse", "--abbrev-ref", "HEAD") != branch {
		t.Fatal("volver movió HEAD o la rama")
	}
	if strings.Contains(git(t, root, "diff", "--cached", "--name-only"), "c.txt") {
		t.Fatal("volver tocó el índice")
	}
	if err := (Snapshots{}).Drop(ctx, root, testID); err != nil {
		t.Fatal(err)
	}
}

// serverSide hace de carpeta de trabajo: saca el bundle, cambia c.txt,
// borra nuevo.txt (con un commit del agente), deja un .env (--with-file) y
// cuenta los cambios.
func serverSide(t *testing.T, bundle string, snap domain.Snapshot) domain.HandoffHere {
	ctx := context.Background()
	wd := filepath.Join(t.TempDir(), "work")
	if err := os.Mkdir(wd, 0o700); err != nil {
		t.Fatal(err)
	}
	spec := domain.HandoffSpec{ID: testID, Snapshot: domain.SnapshotGit, Commit: snap.Commit, Files: []string{".env"}}
	if _, err := (Snapshots{}).Unpack(ctx, bundle, wd, spec); err != nil {
		t.Fatal(err)
	}
	if read(t, filepath.Join(wd, "b.txt")) != "be cambiado\n" || git(t, wd, "rev-parse", "--abbrev-ref", "HEAD") != branchWork {
		t.Fatal("la carpeta de trabajo no tiene la foto")
	}
	write(t, filepath.Join(wd, ".env"), "TOKEN=secreto\n")
	write(t, filepath.Join(wd, "a.txt"), "uno\nSERVIDOR\ntres\n")
	git(t, wd, "rm", "-q", "nuevo.txt")
	git(t, wd, "commit", "-qm", "el agente")
	write(t, filepath.Join(wd, "c.txt"), "del servidor\n")
	h := domain.HandoffHere{Spec: spec, WorkDir: wd}
	if n, err := (Snapshots{}).Changes(ctx, h); err != nil || n.Count != 3 || !domain.ValidGitSHA(n.Print) {
		t.Fatalf("cambios: %+v %v", n, err)
	}
	bad := spec
	bad.Commit = strings.Repeat("0", 40)
	if _, err := (Snapshots{}).Unpack(ctx, bundle, t.TempDir(), bad); err == nil {
		t.Fatal("una foto que no es la anunciada")
	}
	return h
}

// TestTreeRoundTrip: el árbol entero (rsync) lleva todo salvo .git y los
// sensibles; al volver, lo que solo cambió allí se instala, lo que cambió
// en los dos lados queda como .servidor y lo borrado allí se aparta.
func TestTreeRoundTrip(t *testing.T) {
	ctx := context.Background()
	root := t.TempDir()
	write(t, filepath.Join(root, "a.txt"), "a\n")
	write(t, filepath.Join(root, "sub", "b.txt"), "b\n")
	write(t, filepath.Join(root, "borrar.txt"), "x\n")
	write(t, filepath.Join(root, ".env"), "S=1\n")
	snap, err := Snapshots{}.Take(ctx, root, testID, domain.SnapshotRsync)
	if err != nil || snap.Files != 3 || snap.Manifest[".env"] != "" {
		t.Fatalf("foto: %+v %v", snap, err)
	}
	tarFile := filepath.Join(t.TempDir(), "s.tar")
	if err := (Snapshots{}).Write(ctx, root, testID, *snap, tarFile); err != nil {
		t.Fatal(err)
	}
	wd := t.TempDir()
	spec := domain.HandoffSpec{ID: testID, Snapshot: domain.SnapshotRsync}
	base, err := Snapshots{}.Unpack(ctx, tarFile, wd, spec)
	if err != nil || len(base) != 3 {
		t.Fatalf("unpack: %v %v", base, err)
	}
	write(t, filepath.Join(wd, "a.txt"), "a servidor\n")
	write(t, filepath.Join(wd, "sub", "b.txt"), "b servidor\n")
	write(t, filepath.Join(wd, "nuevo.txt"), "n\n")
	_ = os.Remove(filepath.Join(wd, "borrar.txt"))
	h := domain.HandoffHere{Spec: spec, WorkDir: wd, Base: base}
	if n, _ := (Snapshots{}).Changes(ctx, h); n.Count != 4 || n.Print == "" {
		t.Fatalf("cambios: %+v", n)
	}
	backFile := filepath.Join(t.TempDir(), "b.tar")
	back, err := Snapshots{}.Pack(ctx, h, backFile)
	if err != nil {
		t.Fatal(err)
	}
	write(t, filepath.Join(root, "sub", "b.txt"), "b aquí\n")
	res, plan, err := Snapshots{}.Merge(ctx, root, testID, *snap, *back, backFile)
	if err != nil || plan == nil || res.Applied != 3 || len(res.Conflicts) != 1 || res.Conflicts[0] != "sub/b.txt" || len(plan.Ops) != 4 {
		t.Fatalf("merge: %+v %+v %v", res, plan, err)
	}
}

func TestReadTarRejects(t *testing.T) {
	if _, err := readTar(filepath.Join(t.TempDir(), "no"), t.TempDir()); err == nil {
		t.Fatal("sin archivo")
	}
	if safePath("../x") || safePath(".git/config") || safePath("/abs") || !safePath("a:b/c") {
		t.Fatal("safePath")
	}
}
