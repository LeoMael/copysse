package main

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// TestSpaceCodes: el código de emparejar y el de recuperación nunca van en el
// JSON; con --json, solo a un archivo nuevo.
func TestSpaceCodes(t *testing.T) {
	home, _ := hubCLI(t)
	mustJSON(t, "", "server", "add", "vps", "leo@vps")
	rec, pair := filepath.Join(home, "recuperacion.txt"), filepath.Join(home, "codigo.txt")
	for _, bad := range []string{"--recovery-code", "--recovery-file " + rec, "--recovery-code --recovery-file " + rec + " --passphrase-stdin"} {
		wantCode(t, 2, "usage", "", append([]string{"space", "new", "trabajo", "--encrypted"}, strings.Fields(bad)...)...)
	}
	wantCode(t, 2, "usage", "", "space", "new", "trabajo", "--plain", "--recovery-code", "--recovery-file", rec)
	_, _, out := jsonRun(t, "", "space", "new", "trabajo", "--encrypted", "--recovery-code", "--recovery-file", rec, "--json")
	code := readSecret(t, rec)
	if strings.Contains(out, code) || len(code) != 26 {
		t.Fatalf("código %q en %s", code, out)
	}
	wantCode(t, 2, "usage", "", "space", "new", "otro", "--encrypted", "--recovery-code", "--recovery-file", rec)
	wantCode(t, 2, "usage", "", "space", "pair", "trabajo")
	d := mustJSON(t, "", "space", "pair", "trabajo", "--code-file", pair)
	if c := readSecret(t, pair); len(c) != 14 || d["name"] != "trabajo" || d["expires_at"] == "" || len(d) != 3 {
		t.Fatalf("pair: %v", d)
	}
	wantCode(t, 2, "usage", "", "space", "pair", "trabajo", "--code-file", pair)
	exit, _, out := jsonRun(t, "", "space", "pair", "trabajo")
	shown := regexp.MustCompile(`[0-9A-Z]{4}-[0-9A-Z]{4}-[0-9A-Z]{4}`).FindString(out)
	if exit != 0 || shown == "" || !strings.Contains(out, "space open trabajo --code") {
		t.Fatalf("en la terminal: %d %s", exit, out)
	}
	// Como en otro equipo: sin la llave guardada.
	if err := os.RemoveAll(filepath.Join(home, ".config", "copysse")); err != nil {
		t.Fatal(err)
	}
	mustJSON(t, "", "server", "add", "vps", "leo@vps")
	wantCode(t, 8, "wrong_passphrase", readSecret(t, pair)+"\n", "space", "open", "trabajo", "--code", "--passphrase-stdin")
	if d := mustJSON(t, shown+"\n", "space", "open", "trabajo", "--code", "--passphrase-stdin"); d["opened"] != true {
		t.Fatalf("open --code: %v", d)
	}
}

func readSecret(t *testing.T, path string) string {
	t.Helper()
	fi, err := os.Stat(path)
	if err != nil || fi.Mode().Perm() != 0o600 {
		t.Fatalf("%s: %v %v", path, fi, err)
	}
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return strings.TrimSpace(string(b))
}

// TestVersionJSON: lo que otro programa mira antes de usar copysse.
func TestVersionJSON(t *testing.T) {
	hubCLI(t)
	d := mustJSON(t, "", "version")
	if fs, _ := d["features"].([]any); d["version"] != Version || len(fs) != 5 || fs[1] != "server_run" {
		t.Fatalf("version --json: %v", d)
	}
	if code, _, out := jsonRun(t, "", "version"); code != 0 || strings.TrimSpace(out) != "copysse "+Version {
		t.Fatalf("version: %d %q", code, out)
	}
}
