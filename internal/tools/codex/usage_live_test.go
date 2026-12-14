package codex

import (
	"context"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"copysse/internal/domain"
)

// fakeAppServer es un `codex app-server` falso: lee los mensajes de uno en
// uno, contesta initialize, apunta su CODEX_HOME y contesta
// account/rateLimits/read con reply; luego espera a que se cierre la entrada
// (como el de verdad).
func fakeAppServer(t *testing.T, reply string) string {
	t.Helper()
	bin := filepath.Join(t.TempDir(), "codex")
	script := `#!/bin/sh
[ "$1" = "app-server" ] || exit 2
while IFS= read -r line; do
  case "$line" in
    *'"initialize"'*) echo '{"id":1,"result":{"userAgent":"x"}}' ;;
    *'account/rateLimits/read'*)
      echo "$CODEX_HOME" > "$CODEX_HOME/../home-visto"
      echo '{"method":"remoteControl/status/changed","params":{}}'
      echo '` + reply + `' ;;
  esac
done
`
	if err := os.WriteFile(bin, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	return bin
}

func TestProbeUsageAsksAppServer(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("script de shell")
	}
	reply := `{"id":2,"result":{"rateLimits":{"primary":{"usedPercent":100,"windowDurationMins":300,"resetsAt":1797270000},` +
		`"secondary":{"usedPercent":62,"windowDurationMins":10080,"resetsAt":null},"planType":"plus"}}}`
	base := t.TempDir()
	home := filepath.Join(base, "codex2")
	mkdir(t, home)
	tool := &Tool{Bin: fakeAppServer(t, reply)}
	start := time.Now()
	u, err := tool.ProbeUsage(context.Background(), account("2", home))
	if err != nil {
		t.Fatalf("ProbeUsage: %v", err)
	}
	if time.Since(start) > 10*time.Second {
		t.Errorf("tardó %v: no cerró la entrada al recibir la respuesta", time.Since(start))
	}
	if u.Plan != "plus" || len(u.Windows) != 2 || u.ReadAt.IsZero() {
		t.Fatalf("Usage = %+v", u)
	}
	if w := u.Windows[0]; w.Kind != domain.UsageFiveHours || w.LeftPercent() != 0 || w.ResetsAt.Unix() != 1797270000 {
		t.Errorf("5 h = %+v", w)
	}
	if w := u.Windows[1]; w.Kind != domain.UsageWeek || w.UsedPercent != 62 || !w.ResetsAt.IsZero() {
		t.Errorf("semana = %+v", w)
	}
	seen, _ := os.ReadFile(filepath.Join(base, "home-visto"))
	if strings.TrimSpace(string(seen)) != home {
		t.Errorf("CODEX_HOME = %q, quería %q", seen, home)
	}
}

func TestProbeUsageErrors(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("script de shell")
	}
	cases := map[string]struct{ reply, want string }{
		"sin sesión": {`{"error":{"code":-32600,"message":"codex account authentication required to read rate limits"},"id":2}`,
			"no tiene sesión de ChatGPT"},
		"otro error":  {`{"error":{"code":-1,"message":"boom"},"id":2}`, "boom"},
		"sin límites": {`{"id":2,"result":{"rateLimits":{"primary":null}}}`, "ningún límite"},
	}
	for name, c := range cases {
		home := filepath.Join(t.TempDir(), "h")
		mkdir(t, home)
		_, err := (&Tool{Bin: fakeAppServer(t, c.reply)}).ProbeUsage(context.Background(), account("2", home))
		if err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: err = %v, quería %q", name, err, c.want)
		}
	}
}

func TestProbeUsageOldCodex(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("script de shell")
	}
	bin := filepath.Join(t.TempDir(), "codex")
	if err := os.WriteFile(bin, []byte("#!/bin/sh\necho \"error: unrecognized subcommand 'app-server'\" >&2\nexit 2\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	_, err := (&Tool{Bin: bin}).ProbeUsage(context.Background(), account("2", t.TempDir()))
	if err == nil || !strings.Contains(err.Error(), "unrecognized subcommand") {
		t.Errorf("err = %v", err)
	}
}
