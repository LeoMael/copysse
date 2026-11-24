package extkit

import (
	"testing"

	"copysse/internal/domain"
)

func pf(path, data string, mode uint32) domain.PayloadFile {
	return domain.PayloadFile{Path: path, Mode: mode, Data: []byte(data)}
}

func TestHashTreeStableAndOrderIndependent(t *testing.T) {
	a := []domain.PayloadFile{pf("SKILL.md", "x", 0o644), pf("a/b.txt", "y", 0o644), pf("z.sh", "z", 0o755)}
	b := []domain.PayloadFile{a[2], a[0], a[1]}
	h := HashTree(a)
	if len(h) != 64 {
		t.Fatalf("hash %q no es sha256 hex", h)
	}
	if HashTree(b) != h {
		t.Error("el hash depende del orden")
	}
	if HashTree(a) != h {
		t.Error("el hash no es estable")
	}
	if HashTree(nil) != HashTree([]domain.PayloadFile{}) {
		t.Error("nil y vacío deben coincidir")
	}
}

func TestHashTreeSensitivity(t *testing.T) {
	base := []domain.PayloadFile{pf("a", "1", 0o644), pf("b", "2", 0o644)}
	h := HashTree(base)
	cases := map[string][]domain.PayloadFile{
		"contenido":   {pf("a", "1", 0o644), pf("b", "3", 0o644)},
		"ruta":        {pf("a", "1", 0o644), pf("c", "2", 0o644)},
		"ejecutable":  {pf("a", "1", 0o755), pf("b", "2", 0o644)},
		"archivo más": {pf("a", "1", 0o644), pf("b", "2", 0o644), pf("c", "", 0o644)},
		"frontera":    {pf("a", "1b", 0o644)}, // "a"+"1" + "b"+"2" no puede colisionar con otros reparticiones
	}
	for name, files := range cases {
		if HashTree(files) == h {
			t.Errorf("%s: el hash no cambió", name)
		}
	}
	// Permisos que no son de ejecución no cuentan; el bit de grupo/otros sí es ejecución.
	if HashTree([]domain.PayloadFile{pf("a", "1", 0o600), pf("b", "2", 0o666)}) != h {
		t.Error("los permisos sin ejecución no deben cambiar el hash")
	}
	if HashTree([]domain.PayloadFile{pf("a", "1", 0o645), pf("b", "2", 0o644)}) == h {
		t.Error("un bit de ejecución en 'otros' debe contar")
	}
}

func TestHashTreeIgnoresEphemeral(t *testing.T) {
	clean := []domain.PayloadFile{pf("SKILL.md", "x", 0o644)}
	noisy := append([]domain.PayloadFile{
		pf(".DS_Store", "m", 0o644), pf(".git/HEAD", "ref", 0o644), pf("sub/.git/config", "c", 0o644),
		pf(".in_use", "", 0o644), pf("build.tmp", "t", 0o644), pf("d/x.tmp", "t", 0o644),
		pf("sub/.DS_Store", "m", 0o644),
	}, clean...)
	if HashTree(noisy) != HashTree(clean) {
		t.Error("los archivos efímeros cambian el hash")
	}
	if HashTree([]domain.PayloadFile{pf("tmp", "x", 0o644)}) == HashTree(nil) {
		t.Error("un archivo llamado tmp (sin extensión .tmp) sí cuenta")
	}
}

func TestHashTreeNormalizesSeparators(t *testing.T) {
	a := []domain.PayloadFile{pf(`a\b.txt`, "x", 0o644)}
	b := []domain.PayloadFile{pf("a/b.txt", "x", 0o644)}
	if HashTree(a) != HashTree(b) {
		t.Error("'\\' y '/' deben dar el mismo hash")
	}
}

func TestIsEphemeral(t *testing.T) {
	cases := map[string]bool{
		"SKILL.md": false, ".DS_Store": true, "a/.DS_Store": true, ".git": true, ".git/x": true,
		".gitignore": false, ".in_use": true, "a.tmp": true, "tmp/a": false, "a.tmp/b": false, "x.TMP": false,
	}
	for in, want := range cases {
		if got := IsEphemeral(in); got != want {
			t.Errorf("IsEphemeral(%q) = %v, se esperaba %v", in, got, want)
		}
	}
}
