package gitsnap

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"copysse/internal/app"
	"copysse/internal/domain"
	"copysse/internal/fsplan"
)

// Pruebas de regresión de la segunda ronda de revisión de la auditoría de
// la fase 3 (docs/AUDITORIA_FASE3.md, R2-1 a R2-4, R2-6 y R2-7): sus
// pruebas de concepto, invertidas.

// TestTreeNextKeepsHeldBase (R2-1, rsync): un archivo ignorado aquí que el
// servidor anuncia igual en una vuelta no entra en la base de la siguiente,
// así que «borrarlo» después no aparta el de aquí.
func TestTreeNextKeepsHeldBase(t *testing.T) {
	root := project(t) // node_modules/x.js, ignorado aquí
	snap, h := treeServer(t, root)
	if _, ok := snap.Manifest["node_modules/x.js"]; ok {
		t.Fatal("lo ignorado viajó")
	}
	os.Remove(filepath.Join(h.WorkDir, ".gitignore"))
	write(t, filepath.Join(h.WorkDir, "node_modules", "x.js"), "ignorado\n")
	res1, plan1 := packMerge(t, root, *snap, &h)
	if _, ok := res1.Next.Manifest["node_modules/x.js"]; ok {
		t.Fatalf("lo ignorado aquí entró en la base de la próxima vuelta: %v", res1.Next.Manifest)
	}
	if res1.Next.Manifest[".gitignore"] != snap.Manifest[".gitignore"] {
		t.Fatal("el .gitignore retenido no sigue con la base de antes")
	}
	applySimple(t, plan1)
	os.Remove(filepath.Join(h.WorkDir, "node_modules", "x.js"))
	res2, plan2 := packMerge(t, root, res1.Next, &h)
	for _, op := range plan2.Ops {
		if m, ok := op.(fsplan.MoveToBackup); ok && strings.Contains(m.Path, "node_modules") {
			t.Errorf("la vuelta 2 aparta %s (held=%v)", m.Path, res2.Held)
		}
	}
}

// TestTreeDeleteIgnoredHeld (R2-1, rsync): un borrado del servidor de algo
// que aquí está ignorado no se aplica: se nombra en Held.
func TestTreeDeleteIgnoredHeld(t *testing.T) {
	root := project(t)
	snap, h := treeServer(t, root)
	snap.Manifest["node_modules/x.js"] = sum("ignorado\n") // una base que ya lo tuviera
	res, plan := packMerge(t, root, *snap, &h)
	if !contains(res.Held, "node_modules/x.js") || len(plan.Ops) != 0 {
		t.Fatalf("held %v, plan %+v", res.Held, plan.Ops)
	}
}

// TestGitNextKeepsIgnored (R2-1, git): lo mismo con git, donde la base de
// la vuelta 2 es B.
func TestGitNextKeepsIgnored(t *testing.T) {
	root := project(t)
	snap, h := takeAndSend(t, root, domain.Snapshot{Kind: domain.SnapshotGit})
	write(t, filepath.Join(h.WorkDir, ".gitignore"), "")
	write(t, filepath.Join(h.WorkDir, "node_modules", "x.js"), "ignorado\n")
	git(t, h.WorkDir, "add", "-A")
	git(t, h.WorkDir, "commit", "-qm", "x")
	res1, _ := packMerge(t, root, *snap, &h)
	git(t, h.WorkDir, "rm", "-q", "-r", "node_modules")
	git(t, h.WorkDir, "commit", "-qm", "y")
	res2, _ := packMerge(t, root, res1.Next, &h)
	if !fileExists(filepath.Join(root, "node_modules", "x.js")) {
		t.Errorf("se borró node_modules/x.js (held=%v)", res2.Held)
	}
}

// TestGitBranchWithoutSecrets (R2-2): lo sensible que el agente deja sin
// commit no está en la rama de vuelta ni en su historia (un `git push
// --all` o un merge no lo publican): solo en refs/copysse/sensibles/<id>,
// que es lo que se nombra.
func TestGitBranchWithoutSecrets(t *testing.T) {
	root := project(t)
	snap, h := takeAndSend(t, root, domain.Snapshot{Kind: domain.SnapshotGit})
	secrets := []string{".env.production", "deploy/id_ed25519"}
	write(t, filepath.Join(h.WorkDir, secrets[0]), "AWS_SECRET_ACCESS_KEY=abc\n")
	write(t, filepath.Join(h.WorkDir, secrets[1]), "-----BEGIN OPENSSH PRIVATE KEY-----\n")
	write(t, filepath.Join(h.WorkDir, "c.txt"), "del servidor\n")
	res, _ := packMerge(t, root, *snap, &h)
	if res.SensitiveRef != refSensitive+testID || read(t, filepath.Join(root, "c.txt")) != "del servidor\n" {
		t.Fatalf("vuelta: %+v", res)
	}
	branch := git(t, root, "rev-parse", "refs/heads/"+res.Branch)
	if res.Next.Commit != branch || git(t, root, "rev-parse", refBack+testID) != branch {
		t.Fatalf("la base y refs/copysse/back no son la rama: %s %s", res.Next.Commit, branch)
	}
	tree := git(t, root, "ls-tree", "-r", "--name-only", res.Branch)
	kept := git(t, root, "ls-tree", "-r", "--name-only", res.SensitiveRef)
	for _, n := range secrets {
		if strings.Contains(tree, n) || !strings.Contains(kept, n) || !contains(res.Held, n) {
			t.Errorf("%s: en la rama %v, en %s %v, held %v", n, strings.Contains(tree, n), res.SensitiveRef,
				strings.Contains(kept, n), res.Held)
		}
	}
	if !strings.Contains(tree, "c.txt") {
		t.Fatal("la rama perdió lo normal")
	}
	for _, rev := range []string{"--branches", res.Written} {
		if log := git(t, root, "log", rev, "--name-only", "--format=", "--", secrets[0]); log != "" {
			t.Errorf("%s está en la historia de %s", secrets[0], rev)
		}
	}
}

// TestSensitiveNotInSnapshot (R2-3): a la ida, lo sensible sin seguimiento
// que el patrón de antes dejaba pasar no entra en S.
func TestSensitiveNotInSnapshot(t *testing.T) {
	root := project(t)
	names := []string{"secrets.py", "config/credentials.json.bak", "deploy/secrets.sh", "prod.env"}
	for _, n := range names {
		write(t, filepath.Join(root, n), "API_KEY=real\n")
	}
	snap, err := Snapshots{}.Take(context.Background(), root, testID, domain.SnapshotGit)
	if err != nil {
		t.Fatal(err)
	}
	tree := git(t, root, "ls-tree", "-r", "--name-only", snap.Commit)
	for _, n := range names {
		if strings.Contains(tree, n) {
			t.Errorf("%s (sin seguimiento) viaja al servidor", n)
		}
	}
}

// TestBrokenNestedGit (R2-4): un .git roto dentro del árbol no bloquea la
// foto rsync, salvo que sus atributos pidan un filtro de cifrado.
func TestBrokenNestedGit(t *testing.T) {
	for name, mk := range map[string]func(dir string){
		"gitfile-roto": func(d string) { write(t, filepath.Join(d, ".git"), "gitdir: ../../.git/modules/vendor\n") },
		"git-vacio":    func(d string) { os.MkdirAll(filepath.Join(d, ".git"), 0o755) },
		"fixture": func(d string) {
			os.MkdirAll(filepath.Join(d, ".git", "objects"), 0o755)
			write(t, filepath.Join(d, ".git", "HEAD"), "ref: refs/heads/main\n")
		},
	} {
		root := brokenNested(t, mk)
		snap, err := Snapshots{}.Take(context.Background(), root, testID, domain.SnapshotRsync)
		if err != nil || snap.Manifest["vendor/lib/x.go"] == "" {
			t.Errorf("%s: %v", name, err)
		}
		write(t, filepath.Join(root, "vendor", "lib", "cfg", ".gitattributes"), "*.lfs filter=lfs\nclave.txt filter=git-crypt\n")
		_, err = Snapshots{}.Take(context.Background(), root, testID, domain.SnapshotRsync)
		if !errors.Is(err, app.ErrUnsupported) || !strings.Contains(err.Error(), "git-crypt") {
			t.Errorf("%s con filtro: %v", name, err)
		}
	}
}

// brokenNested es un proyecto sin git con vendor/lib, que mk convierte en
// un repositorio roto.
func brokenNested(t *testing.T, mk func(dir string)) string {
	root := t.TempDir()
	write(t, filepath.Join(root, "a.txt"), "a\n")
	sub := filepath.Join(root, "vendor", "lib")
	write(t, filepath.Join(sub, "x.go"), "package x\n")
	mk(sub)
	return root
}

// TestTreeSubmoduleHeld (R2-6): con rsync, en un repositorio con un
// submódulo, la vuelta no muere en check-ignore: lo de dentro del
// submódulo se retiene.
func TestTreeSubmoduleHeld(t *testing.T) {
	root := project(t)
	lib := t.TempDir()
	git(t, lib, "init", "-q")
	write(t, filepath.Join(lib, "f.c"), "x\n")
	git(t, lib, "add", "f.c")
	git(t, lib, "commit", "-qm", "f")
	git(t, root, "-c", "protocol.file.allow=always", "submodule", "add", "-q", lib, "sub")
	git(t, root, "commit", "-qm", "sub")
	snap, h := treeServer(t, root)
	if _, ok := snap.Manifest["sub/f.c"]; !ok {
		t.Fatalf("sub/f.c no viaja: %v", snap.Manifest)
	}
	write(t, filepath.Join(h.WorkDir, "sub", "f.c"), "trabajo del agente\n")
	write(t, filepath.Join(h.WorkDir, "a.txt"), "del servidor\n")
	res, plan := packMerge(t, root, *snap, &h)
	if !contains(res.Held, "sub/f.c") || res.Applied != 1 {
		t.Fatalf("held %v, applied %d", res.Held, res.Applied)
	}
	applySimple(t, plan)
	if read(t, filepath.Join(root, "sub", "f.c")) != "x\n" || read(t, filepath.Join(res.HeldDir, "sub", "f.c")) != "trabajo del agente\n" {
		t.Fatal("se escribió en el submódulo o no se retuvo")
	}
}

// TestHeldDirUnique (R2-7): dos vueltas en el mismo segundo no comparten
// la carpeta de retenidos, y planificar no la crea.
func TestHeldDirUnique(t *testing.T) {
	parent := t.TempDir()
	a, err := heldDirName(parent, testID)
	if err != nil {
		t.Fatal(err)
	}
	b, _ := heldDirName(parent, testID)
	if a == b || filepath.Dir(a) != parent || !strings.HasPrefix(filepath.Base(a), testID+"-") || fileExists(a) {
		t.Fatalf("carpetas de retenidos: %s %s", a, b)
	}
}

// TestTrackedSensitiveWritten: un archivo ya seguido aquí con un nombre
// sensible (credentials.go en el repositorio) no se retiene al volver: ya
// viajó y está en la historia. El cambio del agente se escribe y va en la
// rama; un credentials.json nuevo del agente sí se retiene.
func TestTrackedSensitiveWritten(t *testing.T) {
	root := project(t)
	code := filepath.Join("internal", "auth", "credentials.go")
	write(t, filepath.Join(root, code), "package auth\n")
	git(t, root, "add", code)
	git(t, root, "commit", "-qm", "credentials.go")
	snap, h := takeAndSend(t, root, domain.Snapshot{Kind: domain.SnapshotGit})
	write(t, filepath.Join(h.WorkDir, code), "package auth // del agente\n")
	write(t, filepath.Join(h.WorkDir, "credentials.json"), `{"key":"x"}`)
	res, _ := packMerge(t, root, *snap, &h)
	if read(t, filepath.Join(root, code)) != "package auth // del agente\n" || contains(res.Held, "internal/auth/credentials.go") {
		t.Fatalf("el cambio al archivo seguido no se aplicó: held %v", res.Held)
	}
	if git(t, root, "show", res.Branch+":internal/auth/credentials.go") != "package auth // del agente" {
		t.Fatal("el cambio al archivo seguido no está en la rama")
	}
	tree := git(t, root, "ls-tree", "-r", "--name-only", res.Branch)
	if !contains(res.Held, "credentials.json") || fileExists(filepath.Join(root, "credentials.json")) ||
		strings.Contains(tree, "credentials.json") || res.SensitiveRef == "" {
		t.Fatalf("credentials.json nuevo no se retuvo: held %v, ref %q", res.Held, res.SensitiveRef)
	}
}
