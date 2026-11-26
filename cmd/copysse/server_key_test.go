package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// fakeKeygen es un ssh-keygen que escribe la llave de -f sin generar nada.
const fakeKeygen = "#!/bin/sh\nwhile [ $# -gt 0 ]; do [ \"$1\" = -f ] && f=$2; shift; done\n" +
	"echo privada > \"$f\"\necho 'ssh-ed25519 AAAAC3NzaPRUEBA copysse' > \"$f.pub\"\n"

// TestServerKey (fallo 5): server key muestra la llave pública que usaría
// copysse; sin ninguna, falla con no_ssh_key; --create pide create_key y
// crea la dedicada; --key cambia el comentario por "copysse".
func TestServerKey(t *testing.T) {
	home := isolate(t)
	fakeBin(t, home, "ssh-keygen", fakeKeygen)
	code, obj, _ := jsonRun(t, "", "server", "key", "--json")
	if code != 1 || obj["error"].(map[string]any)["code"] != "no_ssh_key" {
		t.Fatalf("sin llave: %d %v", code, obj)
	}
	if code, _, text := jsonRun(t, "", "server", "key"); code != 1 || !strings.Contains(text, "copysse server key --dedicated") {
		t.Fatalf("sin llave (texto): %d %s", code, text)
	}
	code, obj, _ = jsonRun(t, "", "server", "key", "--create", "--json")
	if code != 3 || obj["preview"].(map[string]any)["kind"] != "server_key" || !strings.Contains(fmt.Sprint(obj["confirm"]), "create_key") {
		t.Fatalf("--create sin -y: %d %v", code, obj)
	}
	code, obj, _ = jsonRun(t, "", "server", "key", "--create", "-y", "--json")
	data, _ := obj["data"].(map[string]any)
	pub := filepath.Join(home, ".ssh", "copysse_ed25519.pub")
	if code != 0 || data["created"] != true || data["public"] != "ssh-ed25519 AAAAC3NzaPRUEBA copysse" || data["type"] != "ssh-ed25519" ||
		data["path"] != pub || data["private"] != strings.TrimSuffix(pub, ".pub") {
		t.Fatalf("--create -y: %d %v", code, obj)
	}
	if code, _, text := jsonRun(t, "", "server", "key"); code != 0 || !strings.HasPrefix(text, "ssh-ed25519 AAAAC3NzaPRUEBA copysse\n") {
		t.Fatalf("texto: %d %q", code, text)
	}
	other := filepath.Join(home, "otra")
	if err := os.WriteFile(other+".pub", []byte("ssh-rsa AAAAB3NzaOTRA leo@portatil\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	code, obj, _ = jsonRun(t, "", "server", "key", "--key", other, "--json")
	if data, _ := obj["data"].(map[string]any); code != 0 || data["public"] != "ssh-rsa AAAAB3NzaOTRA copysse" || data["created"] != false ||
		data["type"] != "ssh-rsa" {
		t.Fatalf("--key: %d %v", code, obj)
	}
}

// TestServerKeyUsage: --create no va con --key, una --key que no existe y
// los argumentos sueltos son errores de uso; la ayuda la nombra.
func TestServerKeyUsage(t *testing.T) {
	home := isolate(t)
	for _, args := range [][]string{{"server", "key", "--create", "--key", "x"},
		{"server", "key", "--dedicated", "--key", "x"}, {"server", "key", "--key", filepath.Join(home, "nada")},
		{"server", "key", "suelto"}} {
		if code, _, text := jsonRun(t, "", args...); code != 2 {
			t.Errorf("%v: %d %s", args, code, text)
		}
	}
	if code, _, text := jsonRun(t, "", "server", "help"); code != 0 || !strings.Contains(text, "copysse server key") {
		t.Fatalf("ayuda: %s", text)
	}
}

// TestServerKeyDedicated (prueba real en el VPS): con id_ed25519 ya aquí,
// --create no crea nada, y --dedicated crea y enseña copysse_ed25519.
func TestServerKeyDedicated(t *testing.T) {
	home := isolate(t)
	fakeBin(t, home, "ssh-keygen", fakeKeygen)
	if err := os.MkdirAll(filepath.Join(home, ".ssh"), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(home, ".ssh", "id_ed25519.pub"), []byte("ssh-ed25519 AAAAOTRA yo@pc\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, obj, _ := jsonRun(t, "", "server", "key", "--create", "-y", "--json"); obj["data"].(map[string]any)["created"] != false {
		t.Fatalf("--create con otra llave: %v", obj)
	}
	code, obj, _ := jsonRun(t, "", "server", "key", "--dedicated", "--json")
	if code != 3 || !strings.Contains(fmt.Sprint(obj["confirm"]), "create_key") {
		t.Fatalf("--dedicated sin -y: %d %v", code, obj)
	}
	code, obj, _ = jsonRun(t, "", "server", "key", "--dedicated", "-y", "--json")
	data, _ := obj["data"].(map[string]any)
	if code != 0 || data["created"] != true || data["path"] != filepath.Join(home, ".ssh", "copysse_ed25519.pub") {
		t.Fatalf("--dedicated -y: %d %v", code, obj)
	}
}
