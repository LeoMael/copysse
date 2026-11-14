package secret

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"filippo.io/age"

	"copysse/internal/domain"
)

func isolate(t *testing.T) string {
	t.Helper()
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, ".config"))
	t.Setenv("XDG_STATE_HOME", filepath.Join(home, ".local", "state"))
	t.Setenv("APPDATA", filepath.Join(home, "AppData"))
	t.Setenv("LOCALAPPDATA", filepath.Join(home, "LocalAppData"))
	return home
}

func pipe(t *testing.T, input string) *os.File {
	t.Helper()
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	go func() { w.WriteString(input); w.Close() }()
	t.Cleanup(func() { r.Close() })
	return r
}

func TestWriteFileAtomicFixesDirPerms(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("permisos Unix")
	}
	d := filepath.Join(t.TempDir(), "tok")
	if err := os.MkdirAll(d, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := WriteFileAtomic(filepath.Join(d, "f"), []byte("x")); err != nil {
		t.Fatal(err)
	}
	if di, _ := os.Stat(d); di.Mode().Perm() != 0o700 {
		t.Errorf("la carpeta quedó con %o", di.Mode().Perm())
	}
	if fi, _ := os.Stat(filepath.Join(d, "f")); fi.Mode().Perm() != 0o600 {
		t.Errorf("el archivo quedó con %o", fi.Mode().Perm())
	}
	// ReplaceFile no toca los permisos de una carpeta existente.
	open := filepath.Join(t.TempDir(), "abierta")
	os.MkdirAll(open, 0o755)
	os.Chmod(open, 0o755)
	if err := ReplaceFile(filepath.Join(open, "c"), []byte("y")); err != nil {
		t.Fatal(err)
	}
	if di, _ := os.Stat(open); di.Mode().Perm() != 0o755 {
		t.Errorf("ReplaceFile cambió la carpeta a %o", di.Mode().Perm())
	}
	if fi, _ := os.Stat(filepath.Join(open, "c")); fi.Mode().Perm() != 0o600 {
		t.Errorf("ReplaceFile: archivo con %o", fi.Mode().Perm())
	}
}

func TestReadHiddenPipe(t *testing.T) {
	p := &Prompt{In: pipe(t, "  secreto-1 \nsegunda\n"), Out: &bytes.Buffer{}}
	a, err := p.ReadHidden("x: ")
	if err != nil || a != "secreto-1" {
		t.Fatalf("1: %q %v", a, err)
	}
	b, err := p.ReadHidden("x: ")
	if err != nil || b != "segunda" {
		t.Fatalf("2: %q %v", b, err)
	}
	if _, err := p.ReadHidden("x: "); err == nil {
		t.Fatal("EOF: se esperaba error")
	}
	if p.IsTerminal() {
		t.Fatal("una tubería no es una terminal")
	}
	// Última línea sin salto final: se acepta.
	q := &Prompt{In: pipe(t, "sin-salto"), Out: &bytes.Buffer{}}
	if s, err := q.ReadHidden("x: "); err != nil || s != "sin-salto" {
		t.Fatalf("sin salto: %q %v", s, err)
	}
}

func TestReadNewPassphrase(t *testing.T) {
	p := &Prompt{In: pipe(t, "frase-larga-de-prueba\nfrase-larga-de-prueba\n"), Out: &bytes.Buffer{}}
	got, err := p.ReadNewPassphrase()
	if err != nil || got != "frase-larga-de-prueba" {
		t.Fatalf("%q %v", got, err)
	}
	p = &Prompt{In: pipe(t, "corta\ncorta\n"), Out: &bytes.Buffer{}}
	if _, err := p.ReadNewPassphrase(); err == nil {
		t.Error("frase corta: se esperaba error")
	}
	p = &Prompt{In: pipe(t, "frase-larga-de-prueba\nfrase-distinta-123\n"), Out: &bytes.Buffer{}}
	if _, err := p.ReadNewPassphrase(); err == nil {
		t.Error("frases distintas: se esperaba error")
	}
}

func TestEncryptDecrypt(t *testing.T) {
	payload := []byte(`{"format":1,"data":"secreto"}`)
	enc, err := Encrypt(payload, "frase-larga-de-prueba")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(string(enc), "-----BEGIN AGE ENCRYPTED FILE-----") {
		t.Errorf("no está armado: %.40q", enc)
	}
	if bytes.Contains(enc, []byte("secreto")) {
		t.Fatal("el texto claro aparece en el cifrado")
	}
	dec, err := Decrypt(enc, "frase-larga-de-prueba")
	if err != nil || !bytes.Equal(dec, payload) {
		t.Fatalf("Decrypt = %q, %v", dec, err)
	}
	if _, err := Decrypt(enc, "otra-frase-equivocada"); !errors.Is(err, ErrWrongPassphrase) {
		t.Errorf("frase incorrecta: %v", err)
	}
	if _, err := Decrypt([]byte("basura"), "frase-larga-de-prueba"); err == nil {
		t.Error("basura: se esperaba error")
	}
	if _, err := Encrypt(payload, ""); err == nil {
		t.Error("sin frase: se esperaba error")
	}
}

// Un archivo que pide un factor de trabajo enorme se rechaza sin calcular
// scrypt (si no, 2^22 son unos 4 GiB de memoria).
func TestDecryptRejectsHugeWorkFactor(t *testing.T) {
	r, err := age.NewScryptRecipient("frase-larga-de-prueba")
	if err != nil {
		t.Fatal(err)
	}
	r.SetWorkFactor(10)
	var buf bytes.Buffer
	w, err := age.Encrypt(&buf, r)
	if err != nil {
		t.Fatal(err)
	}
	w.Write([]byte("hola"))
	w.Close()
	b := buf.Bytes()
	i := bytes.Index(b, []byte("-> scrypt "))
	j := bytes.IndexByte(b[i:], '\n') + i
	hostile := append(append(append([]byte{}, b[:i]...), bytes.TrimSuffix(b[i:j], []byte(" 10"))...), []byte(" 22")...)
	hostile = append(hostile, b[j:]...)
	start := time.Now()
	_, err = Decrypt(hostile, "frase-larga-de-prueba")
	if err == nil || !strings.Contains(err.Error(), "factor de trabajo") {
		t.Fatalf("factor 22: %v", err)
	}
	if d := time.Since(start); d > 2*time.Second {
		t.Fatalf("tardó %v: calculó scrypt", d)
	}
	if out, err := Decrypt(buf.Bytes(), "frase-larga-de-prueba"); err != nil || string(out) != "hola" {
		t.Fatalf("factor 10: %q %v", out, err)
	}
}

func TestWriteNewNeverOverwrites(t *testing.T) {
	home := isolate(t)
	p := filepath.Join(home, "f")
	if err := WriteNew(p, []byte("a")); err != nil {
		t.Fatal(err)
	}
	if err := WriteNew(p, []byte("b")); err == nil {
		t.Fatal("pisó un archivo existente")
	}
	if b, _ := os.ReadFile(p); string(b) != "a" {
		t.Fatalf("contenido: %q", b)
	}
	if runtime.GOOS != "windows" {
		target := filepath.Join(home, "objetivo")
		link := filepath.Join(home, "enlace")
		os.Symlink(target, link)
		if err := WriteNew(link, []byte("c")); err == nil {
			t.Fatal("siguió un enlace simbólico")
		}
		if _, err := os.Stat(target); err == nil {
			t.Fatal("creó el destino del enlace")
		}
		if fi, _ := os.Stat(p); fi.Mode().Perm() != 0o600 {
			t.Fatalf("permisos: %v", fi.Mode())
		}
	}
	b1, err := BackupNew("x", []byte("1"))
	if err != nil {
		t.Fatal(err)
	}
	b2, err := BackupNew("x", []byte("2"))
	if err != nil || b1 == b2 {
		t.Fatalf("respaldos en el mismo segundo: %s %s %v", b1, b2, err)
	}
}

func validPayload() domain.SecretPayload {
	return domain.SecretPayload{Format: domain.SecretFormat, Tool: domain.ToolClaude, Mode: domain.AuthToken,
		Account: "default", CreatedAt: time.Date(2026, 11, 13, 10, 0, 0, 0, time.UTC), SourceHost: "h", Data: "sk-secreto"}
}

func TestParsePayload(t *testing.T) {
	p := validPayload()
	b, err := MarshalPayload(p)
	if err != nil {
		t.Fatal(err)
	}
	// Mismo JSON que escribía internal/claude/auth (formato 1).
	want := `{"format":1,"tool":"claude","mode":"token","account":"default","created_at":"2026-11-13T10:00:00Z","source_host":"h","data":"sk-secreto"}`
	if string(b) != want {
		t.Fatalf("JSON:\n%s\nesperaba:\n%s", b, want)
	}
	got, err := ParsePayload(b)
	if err != nil || got != p {
		t.Fatalf("ParsePayload = %v, %v", got, err)
	}
	bad := map[string]string{
		"campo extra": strings.Replace(want, `"format":1`, `"format":1,"x":2`, 1),
		"no json":     "{",
		"inválida":    strings.Replace(want, `"mode":"token"`, `"mode":"login"`, 1),
		"enorme":      strings.Repeat(" ", MaxPayload+1),
	}
	for name, in := range bad {
		_, err := ParsePayload([]byte(in))
		if err == nil {
			t.Errorf("%s: sin error", name)
		} else if strings.Contains(err.Error(), "sk-secreto") {
			t.Errorf("%s: el error muestra el secreto", name)
		}
	}
}
