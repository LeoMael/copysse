package main

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// Ctrl-C mientras se baja una conversación: sale con 130 y en la carpeta
// temporal no queda nada de copysse (ni objetos a medias ni paquetes en
// claro).
func TestPullInterruptedCleansTemp(t *testing.T) {
	home, proj := hubCLI(t)
	if code, _, out := jsonRun(t, "frase-larga-de-prueba\n", "server", "add", "vps", "leo@vps", "--passphrase-stdin", "--json"); code != 0 {
		t.Fatalf("add: %d %s", code, out)
	}
	if code, _, out := jsonRun(t, "", "push", "--project", proj, "-y", "--json"); code != 0 {
		t.Fatalf("push: %d %s", code, out)
	}
	if err := os.RemoveAll(filepath.Join(home, ".claude", "projects")); err != nil {
		t.Fatal(err)
	}
	// El ssh falso avisa cuando empieza `fetch` y tarda un poco en responder.
	bin := filepath.Join(home, "bin")
	if err := os.Rename(filepath.Join(bin, "ssh"), filepath.Join(bin, "ssh-real")); err != nil {
		t.Fatal(err)
	}
	marker := filepath.Join(home, "bajando")
	fakeBin(t, home, "ssh", "#!/bin/sh\ncase \"$*\" in *\"' hub fetch \"*) : > '"+marker+"'; sleep 1;; esac\nexec '"+
		filepath.Join(bin, "ssh-real")+"' \"$@\"\n")
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go func() {
		for deadline := time.Now().Add(20 * time.Second); time.Now().Before(deadline); time.Sleep(10 * time.Millisecond) {
			if _, err := os.Stat(marker); err == nil {
				cancel() // lo que hace signal.NotifyContext con Ctrl-C
				return
			}
		}
	}()
	var out, errb bytes.Buffer
	c := testCLI(&out, &errb)
	c.notify = func(context.Context) (context.Context, context.CancelFunc) { return ctx, cancel }
	if code := c.main([]string{"pull", "--project", proj, "-y", "--json"}); code != 130 {
		t.Fatalf("código %d: %s %s", code, out.String(), errb.String())
	}
	left, _ := os.ReadDir(os.Getenv("TMPDIR"))
	for _, e := range left {
		if strings.HasPrefix(e.Name(), "copysse") {
			t.Errorf("quedó %s en la carpeta temporal", e.Name())
		}
	}
}

// Una herramienta sin conversaciones en el servidor (opencode; agy las
// tiene desde la fase 2, como experimental): la CLI dice que no está
// disponible para ella, con el código de uso.
func TestHubToolWithoutServer(t *testing.T) {
	hubCLI(t)
	if code, _, out := jsonRun(t, "frase-larga-de-prueba\n", "server", "add", "vps", "leo@vps", "--passphrase-stdin", "--json"); code != 0 {
		t.Fatalf("add: %d %s", code, out)
	}
	for _, args := range [][]string{{"push", "--tool", "opencode"}, {"pull", "--list", "--tool", "opencode"}} {
		code, obj, out := jsonRun(t, "", append(args, "-y", "--json")...)
		if code != 2 || !strings.Contains(out, "no están disponibles para") || obj["error"].(map[string]any)["code"] != "usage" {
			t.Errorf("%v: %d %s", args, code, out)
		}
	}
}
