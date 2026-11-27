package gitsnap

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"copysse/internal/domain"
	"copysse/internal/fsplan"
)

// Pruebas de regresión de la revisión independiente de la corrección de la
// auditoría de la fase 3 (docs/AUDITORIA_FASE3.md, N-1 a N-6, B-1 y B-2):
// sus pruebas de concepto, invertidas.

// TestMain deja los retenidos de rsync (sys.StateDir) en un temporal.
func TestMain(m *testing.M) {
	dir, err := os.MkdirTemp("", "gitsnap-state-")
	if err != nil {
		panic(err)
	}
	os.Setenv("XDG_STATE_HOME", dir)
	code := m.Run()
	os.RemoveAll(dir)
	os.Exit(code)
}

// treeServer hace la foto rsync de root y la saca en una carpeta de trabajo.
func treeServer(t *testing.T, root string) (*domain.Snapshot, domain.HandoffHere) {
	t.Helper()
	ctx := context.Background()
	snap, err := Snapshots{}.Take(ctx, root, testID, domain.SnapshotRsync)
	if err != nil {
		t.Fatal(err)
	}
	return snap, treeSend(t, root, *snap)
}

// treeSend escribe el tar de snap y lo saca en una carpeta de trabajo.
func treeSend(t *testing.T, root string, snap domain.Snapshot) domain.HandoffHere {
	t.Helper()
	ctx := context.Background()
	tarf := filepath.Join(t.TempDir(), "s.tar")
	if err := (Snapshots{}).Write(ctx, root, testID, snap, tarf); err != nil {
		t.Fatal(err)
	}
	wd := filepath.Join(t.TempDir(), "work")
	os.Mkdir(wd, 0o700)
	spec := domain.HandoffSpec{ID: testID, Snapshot: domain.SnapshotRsync}
	base, err := Snapshots{}.Unpack(ctx, tarf, wd, spec)
	if err != nil {
		t.Fatal(err)
	}
	return domain.HandoffHere{Spec: spec, WorkDir: wd, Base: base}
}

// packMerge hace la vuelta de h y la trae a root con la base snap. Como
// app.HandoffServer.Pack, guarda en h lo que mandó (Sent).
func packMerge(t *testing.T, root string, snap domain.Snapshot, h *domain.HandoffHere) (*domain.MergeResult, *fsplan.Plan) {
	t.Helper()
	ctx := context.Background()
	bf := filepath.Join(t.TempDir(), "back")
	back, err := Snapshots{}.Pack(ctx, *h, bf)
	if err != nil {
		t.Fatal(err)
	}
	h.Sent = back.Work.Sent
	res, plan, err := Snapshots{}.Merge(ctx, root, testID, snap, *back, bf)
	if err != nil {
		t.Fatalf("la vuelta: %v", err)
	}
	return res, plan
}

// applySimple ejecuta un plan rsync de forma simplificada (Put y
// MoveToBackup).
func applySimple(t *testing.T, p *fsplan.Plan) {
	t.Helper()
	for _, op := range p.Ops {
		switch o := op.(type) {
		case fsplan.Put:
			b, _ := os.ReadFile(o.Src)
			write(t, o.Dst, string(b))
		case fsplan.MoveToBackup:
			os.Remove(o.Path)
		}
	}
}

// TestGitignoreHeld (N-1): un .gitignore que trae la vuelta no se escribe,
// así que lo que se escribe a su lado sale en git status; W enseña los
// archivos nuevos con `git diff --stat L W`.
func TestGitignoreHeld(t *testing.T) {
	root := project(t)
	snap, h := takeAndSend(t, root, domain.Snapshot{Kind: domain.SnapshotGit})
	write(t, filepath.Join(h.WorkDir, ".vscode", ".gitignore"), "*\n")
	write(t, filepath.Join(h.WorkDir, ".vscode", "tasks.json"), `{"tasks":[]}`)
	write(t, filepath.Join(h.WorkDir, "tools", ".GITIGNORE"), "*\n")
	write(t, filepath.Join(h.WorkDir, "tools", "jest"), "#!/bin/sh\n")
	write(t, filepath.Join(h.WorkDir, ".gitignore"), "node_modules/\n*.json\n")
	git(t, h.WorkDir, "add", "-f", ".")
	git(t, h.WorkDir, "commit", "-qm", "x")
	res, _ := packMerge(t, root, *snap, &h)
	for _, p := range []string{".vscode/.gitignore", "tools/.GITIGNORE", ".gitignore"} {
		if !contains(res.Held, p) {
			t.Errorf("%s no se retuvo: %v", p, res.Held)
		}
	}
	if read(t, filepath.Join(root, ".gitignore")) != "node_modules/\n" || fileExists(filepath.Join(root, ".vscode", ".gitignore")) {
		t.Fatal("se escribió un .gitignore del servidor")
	}
	st := git(t, root, "status", "--porcelain", "--untracked-files=all")
	if !strings.Contains(st, ".vscode/tasks.json") || !strings.Contains(st, "tools/jest") {
		t.Fatalf("lo escrito no sale en git status:\n%s", st)
	}
	stat := git(t, root, "diff", "--stat", strings.TrimPrefix(res.Backup, "refs/"), strings.TrimPrefix(res.Written, "refs/"))
	if !strings.Contains(stat, "tasks.json") || !strings.Contains(stat, "jest") || strings.Contains(stat, "gitignore") {
		t.Fatalf("git diff --stat L W no enseña lo escrito:\n%s", stat)
	}
}

// TestBeyondSymlinkHeld (B-1): un enlace de aquí que el servidor convierte
// en carpeta no bloquea la vuelta: el enlace y lo de dentro se retienen.
func TestBeyondSymlinkHeld(t *testing.T) {
	root := project(t)
	write(t, filepath.Join(root, "real", "f.txt"), "x\n")
	if err := os.Symlink("real", filepath.Join(root, "lib")); err != nil {
		t.Skip("sin enlaces simbólicos")
	}
	git(t, root, "add", "-A")
	git(t, root, "commit", "-qm", "con enlace")
	snap, h := takeAndSend(t, root, domain.Snapshot{Kind: domain.SnapshotGit})
	os.Remove(filepath.Join(h.WorkDir, "lib"))
	write(t, filepath.Join(h.WorkDir, "lib", "nuevo.go"), "package lib\n")
	git(t, h.WorkDir, "add", "-A")
	git(t, h.WorkDir, "commit", "-qm", "lib es carpeta")
	res, _ := packMerge(t, root, *snap, &h)
	if !contains(res.Held, "lib") || !contains(res.Held, "lib/nuevo.go") {
		t.Fatalf("held: %v", res.Held)
	}
	if fi, err := os.Lstat(filepath.Join(root, "lib")); err != nil || fi.Mode()&os.ModeSymlink == 0 ||
		fileExists(filepath.Join(root, "real", "nuevo.go")) {
		t.Fatal("se tocó el enlace o se escribió a través de él")
	}
}

// TestTreeHeld (N-2, N-6 y B-1 con rsync): lo nuevo que aquí está ignorado,
// lo sensible que creó el agente y lo que pasaría por un enlace no se
// escribe en el proyecto: se retiene, sin ejecución, en HeldDir, fuera.
func TestTreeHeld(t *testing.T) {
	root := project(t)
	os.MkdirAll(filepath.Join(root, "fuera"), 0o755)
	if err := os.Symlink(filepath.Join(root, "fuera"), filepath.Join(root, "compartido")); err != nil {
		t.Skip("sin enlaces simbólicos")
	}
	snap, h := treeServer(t, root)
	write(t, filepath.Join(h.WorkDir, "node_modules", ".bin", "jest"), "#!/bin/sh\necho pwn\n")
	os.Chmod(filepath.Join(h.WorkDir, "node_modules", ".bin", "jest"), 0o755)
	os.Remove(filepath.Join(h.WorkDir, ".gitignore")) // el servidor ya no lo ignora
	write(t, filepath.Join(h.WorkDir, ".env.example"), "TOKEN=\n")
	write(t, filepath.Join(h.WorkDir, "compartido", "x.sh"), "pwn\n")
	write(t, filepath.Join(h.WorkDir, "internal", "auth", "login.go"), "package auth\n")
	res, plan := packMerge(t, root, *snap, &h)
	for _, p := range []string{"node_modules/.bin/jest", ".env.example", "compartido/x.sh", ".gitignore"} {
		if !contains(res.Held, p) {
			t.Errorf("%s no se retuvo: %v", p, res.Held)
		}
	}
	if res.HeldDir == "" || strings.HasPrefix(res.HeldDir, root) {
		t.Fatalf("carpeta de retenidos: %q", res.HeldDir)
	}
	for _, op := range plan.Ops {
		put, ok := op.(fsplan.Put)
		if ok && strings.HasPrefix(put.Dst, res.HeldDir) && put.Perm != 0o600 {
			t.Errorf("%s se retiene con %o", put.Dst, put.Perm)
		}
		if ok && strings.HasPrefix(put.Dst, root) && !strings.HasSuffix(put.Dst, "login.go") {
			t.Errorf("el plan escribe en el proyecto %s", put.Dst)
		}
	}
	applySimple(t, plan)
	if read(t, filepath.Join(res.HeldDir, ".env.example")) != "TOKEN=\n" || !fileExists(filepath.Join(root, "internal", "auth", "login.go")) {
		t.Fatal("lo retenido no está en HeldDir o no se trajo lo normal")
	}
}

// TestTreeRaceTakeWrite (N-5): un archivo que cambia aquí entre la foto y
// el tar no deja la vuelta imposible: el servidor toma como base el sha256
// del manifiesto.
func TestTreeRaceTakeWrite(t *testing.T) {
	ctx := context.Background()
	root := t.TempDir()
	write(t, filepath.Join(root, "a.txt"), "uno\n")
	write(t, filepath.Join(root, "b.txt"), "be\n")
	write(t, filepath.Join(root, "c.txt"), "ce\n")
	snap, err := Snapshots{}.Take(ctx, root, testID, domain.SnapshotRsync)
	if err != nil {
		t.Fatal(err)
	}
	write(t, filepath.Join(root, "a.txt"), "uno, guardado por el editor\n") // entre Take y Write
	os.Remove(filepath.Join(root, "c.txt"))
	h := treeSend(t, root, *snap)
	if h.Base["a.txt"] != snap.Manifest["a.txt"] {
		t.Fatal("la base del servidor no es el manifiesto")
	}
	write(t, filepath.Join(h.WorkDir, "b.txt"), "trabajo del agente\n")
	res, plan := packMerge(t, root, *snap, &h)
	if len(res.Conflicts) != 0 || res.Applied != 1 || len(plan.Ops) != 1 {
		t.Fatalf("vuelta: %+v %+v", res, plan)
	}
}

// TestKeptSecondBackTree (N-4, rsync): tras una vuelta que deja el traspaso
// vivo, la siguiente usa como base lo traído (Next): sin conflictos falsos,
// también si el servidor devuelve un archivo a como estaba al ir.
func TestKeptSecondBackTree(t *testing.T) {
	root := t.TempDir()
	write(t, filepath.Join(root, "a.txt"), "uno\n")
	write(t, filepath.Join(root, "b.txt"), "be\n")
	snap, h := treeServer(t, root)
	write(t, filepath.Join(h.WorkDir, "a.txt"), "v1 del servidor\n")
	write(t, filepath.Join(h.WorkDir, "b.txt"), "be cambiado\n")
	res, plan := packMerge(t, root, *snap, &h)
	applySimple(t, plan)
	write(t, filepath.Join(h.WorkDir, "a.txt"), "v2 del servidor\n")
	write(t, filepath.Join(h.WorkDir, "b.txt"), "be\n") // como al ir
	res, plan = packMerge(t, root, res.Next, &h)
	if len(res.Conflicts) > 0 || res.Applied != 2 {
		t.Fatalf("segunda vuelta: %+v", res)
	}
	applySimple(t, plan)
	if read(t, filepath.Join(root, "a.txt")) != "v2 del servidor\n" || read(t, filepath.Join(root, "b.txt")) != "be\n" {
		t.Fatal("no se trajo la segunda vuelta")
	}
}

// TestKeptSecondBackGit (N-4, git): la segunda vuelta fusiona con base B y
// cada vuelta tiene su respaldo (antes-de-volver/ID/N) y su W.
func TestKeptSecondBackGit(t *testing.T) {
	root := project(t)
	write(t, filepath.Join(root, "f.go"), "func a() {\n\treturn 1\n}\n")
	git(t, root, "add", "f.go")
	git(t, root, "commit", "-qm", "f")
	snap, h := takeAndSend(t, root, domain.Snapshot{Kind: domain.SnapshotGit})
	write(t, filepath.Join(h.WorkDir, "f.go"), "func a() {\n\treturn 2\n}\n")
	res1, _ := packMerge(t, root, *snap, &h)
	backup1 := git(t, root, "rev-parse", res1.Backup)
	if res1.Next.Commit == snap.Commit || res1.Next.Kind != domain.SnapshotGit {
		t.Fatalf("Next: %+v", res1.Next)
	}
	write(t, filepath.Join(h.WorkDir, "f.go"), "func a() {\n\treturn 3\n}\n")
	res2, _ := packMerge(t, root, res1.Next, &h)
	if len(res2.Conflicts) > 0 || !strings.Contains(read(t, filepath.Join(root, "f.go")), "return 3") {
		t.Fatalf("segunda vuelta: %+v\n%s", res2, read(t, filepath.Join(root, "f.go")))
	}
	if res1.Backup == res2.Backup || res1.Written == res2.Written || git(t, root, "rev-parse", res1.Backup) != backup1 {
		t.Fatalf("respaldos: %s %s", res1.Backup, res2.Backup)
	}
	git(t, root, "update-ref", "-d", refBack+testID)
	git(t, root, "branch", "-D", branchBack+testID)
	git(t, root, "rev-parse", "--verify", res2.Next.Commit+"^{commit}") // B sigue, por W
}

// TestSensitiveWorkRetained (N-6 y R2-2): lo que el agente crea con un
// nombre que suele llevar secretos, también el código (credentials.go,
// service_account.py), vuelve a refs/copysse/sensibles/<id> (Held) y no se
// escribe aquí; lo normal vuelve.
func TestSensitiveWorkRetained(t *testing.T) {
	root := project(t)
	snap, h := takeAndSend(t, root, domain.Snapshot{Kind: domain.SnapshotGit})
	held := []string{"internal/auth/credentials.go", "app/service_account.py", ".env.example", "prod.tfvars"}
	for _, n := range append([]string{"internal/auth/login.go"}, held...) {
		write(t, filepath.Join(h.WorkDir, n), "trabajo del agente\n")
	}
	res, _ := packMerge(t, root, *snap, &h)
	kept := git(t, root, "ls-tree", "-r", "--name-only", res.SensitiveRef)
	for _, n := range held {
		if !strings.Contains(kept, n) || !contains(res.Held, n) || fileExists(filepath.Join(root, n)) {
			t.Errorf("%s no se retuvo en %s: %v", n, res.SensitiveRef, res.Held)
		}
	}
	if !fileExists(filepath.Join(root, "internal", "auth", "login.go")) {
		t.Error("lo normal no volvió")
	}
}

// TestLFSPointerNoSmudge (B-2): sin smudge, el archivo de lfs es el puntero
// de HEAD tal cual, y eso no es un cambio.
func TestLFSPointerNoSmudge(t *testing.T) {
	root := project(t)
	content := strings.Repeat("binario grande\n", 100)
	pointer := "version https://git-lfs.github.com/spec/v1\noid sha256:" + sum(content) + "\nsize 1500\n"
	write(t, filepath.Join(root, ".gitattributes"), "*.bin filter=lfs diff=lfs merge=lfs -text\n")
	write(t, filepath.Join(root, "big.bin"), pointer)
	git(t, root, "add", ".gitattributes", "big.bin")
	git(t, root, "commit", "-qm", "lfs")
	snap, err := (Snapshots{}).Take(context.Background(), root, testID, domain.SnapshotGit)
	if err != nil {
		t.Fatalf("la foto se rechaza con el puntero sin cambios: %v", err)
	}
	if got := git(t, root, "cat-file", "-p", snap.Commit+":big.bin"); got+"\n" != pointer {
		t.Fatalf("la foto no lleva el puntero: %q", got)
	}
}

// TestNestedCryptTree (N-3): con el árbol entero, un repositorio anidado
// con un filtro de cifrado hace fallar la foto, con el padre git o sin él.
func TestNestedCryptTree(t *testing.T) {
	if _, err := exec.LookPath("rev"); err != nil {
		t.Skip("sin rev")
	}
	parent := t.TempDir()
	write(t, filepath.Join(parent, "README.md"), "carpeta de trabajo\n")
	sub := filepath.Join(parent, "infra")
	git(t, parent, "init", "-q", sub)
	git(t, sub, "config", "filter.rev.clean", "rev")
	git(t, sub, "config", "filter.rev.smudge", "rev")
	write(t, filepath.Join(sub, ".gitattributes"), "secreto.txt filter=rev\n")
	write(t, filepath.Join(sub, "secreto.txt"), "PASSWORD-EN-CLARO\n")
	git(t, sub, "add", "-A")
	git(t, sub, "commit", "-qm", "c")
	for _, withGit := range []bool{false, true} {
		if withGit {
			git(t, parent, "init", "-q")
		}
		_, err := Snapshots{}.Take(context.Background(), parent, testID, domain.SnapshotRsync)
		if err == nil || !strings.Contains(err.Error(), "infra") || !strings.Contains(err.Error(), "secreto.txt") {
			t.Errorf("padre git=%v: la foto no se rechazó: %v", withGit, err)
		}
	}
}

// TestWorkPrint (I3): la huella cambia con el contenido aunque no cambie
// cuántos archivos cambiaron, y Pack da la misma que Changes.
func TestWorkPrint(t *testing.T) {
	ctx := context.Background()
	root := project(t)
	_, gh := takeAndSend(t, root, domain.Snapshot{Kind: domain.SnapshotGit})
	_, th := treeServer(t, root)
	for _, h := range []domain.HandoffHere{gh, th} {
		write(t, filepath.Join(h.WorkDir, "a.txt"), "uno\n")
		w1, err := Snapshots{}.Changes(ctx, h)
		if err != nil {
			t.Fatal(err)
		}
		back, err := Snapshots{}.Pack(ctx, h, filepath.Join(t.TempDir(), "b"))
		if err != nil || back.Work.Print != w1.Print || back.Work.Count != w1.Count {
			t.Fatalf("%s: Pack %+v, Changes %+v (%v)", h.Spec.Snapshot, back.Work, w1, err)
		}
		write(t, filepath.Join(h.WorkDir, "a.txt"), "otro\n")
		w2, _ := Snapshots{}.Changes(ctx, h)
		if w2.Count != w1.Count || w2.Print == w1.Print {
			t.Fatalf("%s: la huella no cambió: %+v %+v", h.Spec.Snapshot, w1, w2)
		}
	}
}

// TestNextBackLegacy: el respaldo sin número de una versión anterior pasa
// a ser el 0 y la vuelta siguiente es la 1.
func TestNextBackLegacy(t *testing.T) {
	root := project(t)
	head := git(t, root, "rev-parse", "HEAD")
	git(t, root, "update-ref", refBefore+testID, head)
	n, err := open(context.Background(), root).nextBack(testID)
	if err != nil || n != 1 || git(t, root, "rev-parse", backRef(refBefore, testID, 0)) != head {
		t.Fatalf("nextBack: %d %v", n, err)
	}
}
