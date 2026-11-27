package gitsnap

import (
	"archive/tar"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"copysse/internal/app"
	"copysse/internal/domain"
)

// Pruebas de regresión de la auditoría de la fase 3 (docs/AUDITORIA_FASE3.md):
// las pruebas de concepto de A2, A3, M2, M5, B3, B6 e I4, invertidas.

func sum(s string) string {
	h := sha256.Sum256([]byte(s))
	return hex.EncodeToString(h[:])
}

// backTar escribe un tar de vuelta con files (nombre → contenido) tal cual.
func backTar(t *testing.T, dst string, files map[string]string) {
	t.Helper()
	f, err := os.Create(dst)
	if err != nil {
		t.Fatal(err)
	}
	tw := tar.NewWriter(f)
	for name, body := range files {
		if err := tw.WriteHeader(&tar.Header{Name: name, Mode: 0o644, Size: int64(len(body)), Typeflag: tar.TypeReg}); err != nil {
			t.Fatal(err)
		}
		tw.Write([]byte(body))
	}
	if err := tw.Close(); err != nil {
		t.Fatal(err)
	}
	f.Close()
}

// TestTreeManifestEscape (A2): la vuelta con el árbol entero rechaza lo que
// un servidor honrado nunca manda: fuera del proyecto, un --with-file,
// nombres que Windows normaliza o lo que no venga en el tar con su sha256.
// (Lo sensible y lo que pasaría por un enlace se retiene: TestTreeHeld.)
func TestTreeManifestEscape(t *testing.T) {
	ctx := context.Background()
	payload := "PAYLOAD\n"
	cases := []struct {
		name string
		key  string
		tar  map[string]string
		sum  string
	}{
		{name: "fuera", key: "../back.d/payload", tar: map[string]string{"payload": payload}},
		{name: "with-file", key: "config/prod.yml", tar: map[string]string{"config/prod.yml": payload}},
		{name: "windows-punto", key: ".git./config", tar: map[string]string{}},
		{name: "windows-8.3", key: "GIT~1/config", tar: map[string]string{}},
		{name: "no-viene", key: "nuevo.txt", tar: map[string]string{}},
		{name: "otro-sha", key: "nuevo.txt", tar: map[string]string{"nuevo.txt": "otra cosa\n"}},
		{name: "sha-raro", key: "nuevo.txt", tar: map[string]string{"nuevo.txt": payload}, sum: "x"},
		{name: "de-más", key: "nuevo.txt", tar: map[string]string{"nuevo.txt": payload, "extra.txt": "x"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			parent := t.TempDir()
			root, outside := filepath.Join(parent, "proyecto"), filepath.Join(parent, "fuera")
			write(t, filepath.Join(root, "a.txt"), "a\n")
			write(t, filepath.Join(root, ".env"), "SECRETO=local\n")
			os.MkdirAll(outside, 0o755)
			if err := os.Symlink(outside, filepath.Join(root, "compartido")); err != nil {
				t.Skip("sin enlaces simbólicos")
			}
			snap, err := Snapshots{}.TakeWith(ctx, root, testID, domain.Snapshot{Kind: domain.SnapshotRsync,
				WithFiles: []string{"config/prod.yml"}})
			if err != nil {
				t.Fatal(err)
			}
			back := domain.HandoffBackInfo{ID: testID, Snapshot: domain.SnapshotRsync, Manifest: map[string]string{}}
			for k, v := range snap.Manifest {
				back.Manifest[k] = v
			}
			back.Manifest[c.key] = sum(payload)
			if c.sum != "" {
				back.Manifest[c.key] = c.sum
			}
			src := filepath.Join(parent, "back")
			backTar(t, src, c.tar)
			_, plan, err := Snapshots{}.Merge(ctx, root, testID, *snap, back, src)
			if err == nil {
				t.Fatalf("la vuelta se aceptó: %+v", plan)
			}
			if !errors.Is(err, app.ErrIntegrity) {
				t.Fatalf("no es un fallo de integridad: %v", err)
			}
		})
	}
}

// TestTreeGitignore (B3): el árbol entero respeta .gitignore a la ida y a la
// vuelta.
func TestTreeGitignore(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("sin git")
	}
	ctx := context.Background()
	root := t.TempDir()
	write(t, filepath.Join(root, ".gitignore"), "node_modules/\n*.log\n")
	write(t, filepath.Join(root, "a.txt"), "a\n")
	write(t, filepath.Join(root, "node_modules", "x.js"), "x\n")
	write(t, filepath.Join(root, "sub", "b.log"), "b\n")
	snap, err := Snapshots{}.Take(ctx, root, testID, domain.SnapshotRsync)
	if err != nil {
		t.Fatal(err)
	}
	if len(snap.Manifest) != 2 || snap.Manifest["a.txt"] == "" || snap.Manifest[".gitignore"] == "" {
		t.Fatalf("la foto no respeta .gitignore: %v", snap.Manifest)
	}
	tarFile := filepath.Join(t.TempDir(), "s.tar")
	if err := (Snapshots{}).Write(ctx, root, testID, *snap, tarFile); err != nil {
		t.Fatal(err)
	}
	wd := t.TempDir()
	spec := domain.HandoffSpec{ID: testID, Snapshot: domain.SnapshotRsync}
	base, err := Snapshots{}.Unpack(ctx, tarFile, wd, spec)
	if err != nil {
		t.Fatal(err)
	}
	write(t, filepath.Join(wd, "node_modules", "y.js"), "del servidor\n")
	write(t, filepath.Join(wd, "c.txt"), "c\n")
	back, err := Snapshots{}.Pack(ctx, domain.HandoffHere{Spec: spec, WorkDir: wd, Base: base}, filepath.Join(t.TempDir(), "b"))
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := back.Manifest["node_modules/y.js"]; ok || back.Manifest["c.txt"] == "" {
		t.Fatalf("la vuelta no respeta .gitignore: %v", back.Manifest)
	}
}

// gitServer saca el bundle de la foto en una carpeta de trabajo nueva.
func gitServer(t *testing.T, bundle string, snap domain.Snapshot) domain.HandoffHere {
	t.Helper()
	wd := filepath.Join(t.TempDir(), "work")
	os.Mkdir(wd, 0o700)
	spec := domain.HandoffSpec{ID: testID, Snapshot: domain.SnapshotGit, Commit: snap.Commit}
	if _, err := (Snapshots{}).Unpack(context.Background(), bundle, wd, spec); err != nil {
		t.Fatal(err)
	}
	return domain.HandoffHere{Spec: spec, WorkDir: wd}
}

// takeAndSend hace la foto git (want) y la saca en el servidor.
func takeAndSend(t *testing.T, root string, want domain.Snapshot) (*domain.Snapshot, domain.HandoffHere) {
	t.Helper()
	ctx := context.Background()
	snap, err := Snapshots{}.TakeWith(ctx, root, testID, want)
	if err != nil {
		t.Fatal(err)
	}
	bundle := filepath.Join(t.TempDir(), "s.bundle")
	if err := (Snapshots{}).Write(ctx, root, testID, *snap, bundle); err != nil {
		t.Fatal(err)
	}
	return snap, gitServer(t, bundle, *snap)
}

// TestGitBackHidden (M2 y M5): la foto no lleva la historia (salvo con
// History), y la vuelta no escribe lo ignorado aquí, lo sensible, los
// --with-file, los enlaces ni los submódulos: se quedan en la rama y se
// nombran en Held.
func TestGitBackHidden(t *testing.T) {
	ctx := context.Background()
	root := project(t)
	write(t, filepath.Join(root, "viejo.txt"), "CLAVE-VIEJA-EN-LA-HISTORIA\n")
	git(t, root, "add", "viejo.txt")
	git(t, root, "commit", "-qm", "con la clave")
	git(t, root, "rm", "-q", "viejo.txt")
	git(t, root, "commit", "-qm", "sin la clave")
	write(t, filepath.Join(root, "config", "prod.yml"), "aquí\n")

	snap, h := takeAndSend(t, root, domain.Snapshot{Kind: domain.SnapshotGit, WithFiles: []string{"config/prod.yml"}})
	if parents := git(t, root, "rev-list", "--parents", "-n1", snap.Commit); strings.Contains(parents, " ") {
		t.Fatalf("S tiene padre sin History: %s", parents)
	}
	if log := git(t, h.WorkDir, "log", "--all", "-p"); strings.Contains(log, "CLAVE-VIEJA") {
		t.Fatal("la historia viajó al servidor")
	}
	if fileExists(filepath.Join(h.WorkDir, "config", "prod.yml")) {
		t.Fatal("el --with-file entró en la foto")
	}
	hostileBack(t, h.WorkDir)
	backFile := filepath.Join(t.TempDir(), "b.bundle")
	back, err := Snapshots{}.Pack(ctx, h, backFile)
	if err != nil {
		t.Fatal(err)
	}
	res, _, err := Snapshots{}.Merge(ctx, root, testID, *snap, *back, backFile)
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range []string{"node_modules/.bin/jest", "notas.md", "dentro.md", ".npmrc", "config/prod.yml"} {
		if !contains(res.Held, p) {
			t.Errorf("no está en Held: %s (%v)", p, res.Held)
		}
	}
	if fileExists(filepath.Join(root, "node_modules", ".bin", "jest")) || fileExists(filepath.Join(root, "notas.md")) ||
		fileExists(filepath.Join(root, ".npmrc")) || read(t, filepath.Join(root, "config", "prod.yml")) != "aquí\n" {
		t.Fatal("la vuelta escribió lo que tenía que dejar en la rama")
	}
	if read(t, filepath.Join(root, "c.txt")) != "del servidor\n" {
		t.Fatal("no se trajo lo normal")
	}
	if !strings.Contains(git(t, root, "ls-tree", "-r", "--name-only", res.Branch), "node_modules/.bin/jest") {
		t.Fatal("lo retenido no está en la rama de vuelta")
	}
}

// hostileBack deja en la carpeta de trabajo lo que un servidor hostil
// metería en B.
func hostileBack(t *testing.T, wd string) {
	write(t, filepath.Join(wd, "node_modules", ".bin", "jest"), "#!/bin/sh\necho pwn\n")
	os.Chmod(filepath.Join(wd, "node_modules", ".bin", "jest"), 0o755)
	git(t, wd, "add", "-f", "node_modules/.bin/jest")
	os.Symlink("/etc/passwd", filepath.Join(wd, "notas.md"))
	os.Symlink("a.txt", filepath.Join(wd, "dentro.md"))
	write(t, filepath.Join(wd, ".npmrc"), "node-options=--require=/tmp/x.js\n")
	git(t, wd, "add", "-f", ".npmrc", "notas.md", "dentro.md")
	write(t, filepath.Join(wd, "config", "prod.yml"), "del servidor\n")
	git(t, wd, "add", "-f", "config/prod.yml")
	write(t, filepath.Join(wd, "c.txt"), "del servidor\n")
	git(t, wd, "add", "c.txt")
	git(t, wd, "commit", "-qm", "el servidor")
}

// TestHoldSubmodules (M2): los submódulos, al añadirlos o al borrarlos, se
// quedan en la rama.
func TestHoldSubmodules(t *testing.T) {
	held, err := repo{}.holdBack([]change{{src: "000000", dst: modeSubmodule, status: "A", path: "sub"},
		{src: modeSubmodule, dst: "000000", status: "D", path: "viejo"}}, nil, nil)
	if err != nil || !held["sub"] || !held["viejo"] {
		t.Fatalf("held: %v %v", held, err)
	}
	if c := parseRaw(":000000 160000 " + strings.Repeat("0", 40) + " " + strings.Repeat("1", 40) + " A\x00sub\x00"); len(c) != 1 ||
		c[0].dst != modeSubmodule || c[0].path != "sub" || c[0].status != "A" {
		t.Fatalf("parseRaw: %+v", c)
	}
}

// TestGitHistory: con History, S lleva la historia de HEAD.
func TestGitHistory(t *testing.T) {
	root := project(t)
	snap, _ := takeAndSend(t, root, domain.Snapshot{Kind: domain.SnapshotGit, History: true})
	if !snap.History || git(t, root, "rev-parse", snap.Commit+"^") != git(t, root, "rev-parse", "HEAD") {
		t.Fatal("S no tiene la historia")
	}
}

// TestGitBackFsck (B6): un árbol con «.GIT» en la vuelta se rechaza al
// traerlo.
func TestGitBackFsck(t *testing.T) {
	ctx := context.Background()
	root := project(t)
	snap, h := takeAndSend(t, root, domain.Snapshot{Kind: domain.SnapshotGit})
	wd := h.WorkDir
	blob := gitIn(t, wd, "hash-object -w --stdin", "[core]\n")
	sub := gitIn(t, wd, "mktree", "100644 blob "+blob+"\tconfig\n")
	tree := gitIn(t, wd, "mktree", "040000 tree "+sub+"\t.GIT\n")
	b := git(t, wd, "commit-tree", tree, "-p", snap.Commit, "-m", "hostil")
	git(t, wd, "update-ref", refBack+testID, b)
	backFile := filepath.Join(t.TempDir(), "b.bundle")
	git(t, wd, "bundle", "create", "-q", backFile, refBack+testID, "^"+snap.Commit)
	back := domain.HandoffBackInfo{ID: testID, Snapshot: domain.SnapshotGit, Commit: b}
	if _, _, err := (Snapshots{}).Merge(ctx, root, testID, *snap, back, backFile); err == nil {
		t.Fatal("se trajo un árbol con .GIT")
	}
}

// gitIn ejecuta git con stdin.
func gitIn(t *testing.T, dir, args, in string) string {
	t.Helper()
	cmd := exec.Command("git", append([]string{"-C", dir}, strings.Fields(args)...)...)
	cmd.Stdin = strings.NewReader(in)
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("git %s: %v", args, err)
	}
	return strings.TrimSpace(string(out))
}

// TestCryptFilter (A3): con un filtro que no es lfs (aquí rev hace de
// git-crypt) no hay foto, ni con git ni con el árbol entero, y la vista
// previa ya lo dice.
func TestCryptFilter(t *testing.T) {
	if _, err := exec.LookPath("rev"); err != nil {
		t.Skip("sin rev")
	}
	ctx := context.Background()
	root := project(t)
	git(t, root, "config", "filter.rev.clean", "rev")
	git(t, root, "config", "filter.rev.smudge", "rev")
	write(t, filepath.Join(root, ".gitattributes"), "secreto.txt filter=rev\n")
	write(t, filepath.Join(root, "secreto.txt"), "PASSWORD-EN-CLARO\n")
	git(t, root, "add", ".gitattributes", "secreto.txt")
	git(t, root, "commit", "-qm", "cifrado")
	if !strings.Contains(git(t, root, "cat-file", "-p", "HEAD:secreto.txt"), "ORALC-NE-DROWSSAP") {
		t.Skip("el filtro de prueba no se aplicó")
	}
	for _, kind := range []string{domain.SnapshotGit, domain.SnapshotRsync} {
		if _, err := (Snapshots{}).Take(ctx, root, testID, kind); !errors.Is(err, app.ErrUsage) {
			t.Fatalf("%s: la foto no falló con un error de uso: %v", kind, err)
		}
	}
	if _, err := (Snapshots{}).Inspect(ctx, root); !errors.Is(err, app.ErrUsage) || !strings.Contains(err.Error(), "secreto.txt") {
		t.Fatalf("inspect: %v", err)
	}
}

// TestLFSPointer (A3): un archivo de lfs que no cambió lleva el puntero de
// HEAD; uno cambiado hace fallar la foto.
func TestLFSPointer(t *testing.T) {
	ctx := context.Background()
	root := project(t)
	content := strings.Repeat("binario grande\n", 100)
	pointer := "version https://git-lfs.github.com/spec/v1\noid sha256:" + sum(content) + "\nsize 1500\n"
	write(t, filepath.Join(root, ".gitattributes"), "*.bin filter=lfs diff=lfs merge=lfs -text\n")
	write(t, filepath.Join(root, "big.bin"), pointer)
	git(t, root, "add", ".gitattributes", "big.bin")
	git(t, root, "commit", "-qm", "lfs")
	write(t, filepath.Join(root, "big.bin"), content) // lo que dejaría el smudge de lfs
	snap, err := Snapshots{}.Take(ctx, root, testID, domain.SnapshotGit)
	if err != nil {
		t.Fatal(err)
	}
	if got := git(t, root, "cat-file", "-p", snap.Commit+":big.bin"); got+"\n" != pointer {
		t.Fatalf("la foto no lleva el puntero: %q", got)
	}
	write(t, filepath.Join(root, "big.bin"), content+"cambiado\n")
	if _, err := (Snapshots{}).Take(ctx, root, "h-20261124-1830-0000", domain.SnapshotGit); !errors.Is(err, app.ErrUsage) {
		t.Fatalf("un archivo de lfs cambiado viajó: %v", err)
	}
}

// TestPathspecMagic (B3): un sensible sin seguimiento cuyo nombre parece un
// pathspec mágico no viaja.
func TestPathspecMagic(t *testing.T) {
	root := project(t)
	write(t, filepath.Join(root, ":!llave.pem"), "PRIVADA\n")
	write(t, filepath.Join(root, ":(glob)x.key"), "PRIVADA\n")
	snap, err := Snapshots{}.Take(context.Background(), root, testID, domain.SnapshotGit)
	if err != nil {
		t.Fatal(err)
	}
	if files := git(t, root, "ls-tree", "-r", "--name-only", snap.Commit); strings.Contains(files, "llave.pem") ||
		strings.Contains(files, "x.key") {
		t.Fatalf("la foto lleva los sensibles: %s", files)
	}
}

// TestWorkCeiling (I4): en la carpeta de trabajo, git no sube a un
// repositorio de más arriba.
func TestWorkCeiling(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("sin git")
	}
	home := t.TempDir()
	git(t, home, "init", "-q")
	wd := filepath.Join(home, "copysse-work", "web-abcdef")
	os.MkdirAll(wd, 0o700)
	ctx := context.Background()
	if _, err := open(ctx, wd).out("rev-parse", "--show-toplevel"); err != nil {
		t.Skip("git no encuentra el repositorio de arriba ni sin el techo")
	}
	if top, err := openWork(ctx, wd).out("rev-parse", "--show-toplevel"); err == nil {
		t.Fatalf("git subió a %s", top)
	}
}

// TestSensitiveNames (B3, N-6 y R2-3): los nombres que suelen llevar
// secretos, también con la cola de una copia; el código con esos nombres
// también cuenta (al volver se retiene).
func TestSensitiveNames(t *testing.T) {
	for _, s := range []string{".env", "a/.env.prod", "id_ecdsa", "id_dsa.pub", "llave.ppk", ".git-credentials", ".pgpass",
		".htpasswd", "kubeconfig", "infra/terraform.tfstate", "infra/terraform.tfstate.backup", "prod.tfvars",
		"service-account-prod.json", "client_secret_1.json", "app.jks", "release.keystore", "home/.docker/config.json",
		".docker/config.json", "credentials", "aws/credentials.csv", "credentials.json", "secrets.yaml", "secrets.toml",
		"service_account.json", "application_default_credentials.json"} {
		if !sensitive(s) {
			t.Errorf("no es sensible: %s", s)
		}
	}
	for _, s := range []string{"secrets.py", "config/secrets.sh", "secrets.rb", "credentials.js", "internal/auth/credentials.go",
		"app/service_account.py", "client_secret_test.go", "credentials.json.bak", "secrets.yaml.dec", "credentials.bak",
		"client_secret.json.orig", "service-account.json~", "server.key.old", "prod.tfvars.orig~", "prod.env", "docker/app.env",
		".env-prod", ".env_local", "secret.yaml", ".vault-token", ".terraformrc", ".s3cfg", "keys.kdbx", ".kube/config",
		"home/.kube/config.bak", "AuthKey_ABC.p8"} {
		if !sensitive(s) {
			t.Errorf("no es sensible (R2-3): %s", s)
		}
	}
	for _, s := range []string{"README.md", "config.json", "docker/config.json", "env.go", "keys.go", "kube/config",
		"environment.ts", "notes.bak", "~", "secretary.go", "main.go.orig"} {
		if sensitive(s) {
			t.Errorf("es sensible: %s", s)
		}
	}
}

func TestSafePathReserved(t *testing.T) {
	for _, bad := range []string{"../x", ".git/config", "/abs", ".git./config", "GIT~1/x", "a/b.", "c "} {
		if safePath(bad) {
			t.Errorf("safePath acepta %q", bad)
		}
	}
	if !safePath("a:b/c") && os.PathSeparator == '/' {
		t.Error("safePath rechaza «:» en Unix")
	}
}
