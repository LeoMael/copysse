package agy

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"copysse/internal/domain"
)

// usageReplyFixture es la respuesta real de agy 1.5.30 (recortada).
const usageReplyFixture = `{"conversation_id":"","status":"SUCCESS","num_turns":0,"usage":{"total_tokens":0},
"command":{"name":"usage","data":{"groups":[
{"name":"Gemini Models","buckets":[
 {"id":"gemini-weekly","window":"weekly","remaining_fraction":0.6234699487686157,"reset_time":"2026-12-19T23:53:30Z"},
 {"id":"gemini-5h","window":"5h","remaining_fraction":0.7751368880271912,"reset_time":"2026-12-14T19:14:39Z"}]},
{"name":"Claude and GPT models","buckets":[
 {"id":"3p-weekly","window":"weekly","remaining_fraction":1,"reset_time":"1970-01-01T00:00:00Z"},
 {"id":"3p-5h","window":"5h","remaining_fraction":1}]},
{"name":"Nuevos Models","buckets":[{"window":"daily","remaining_fraction":0.5},{"window":"5h"}]}]}}}`

func TestParseUsage(t *testing.T) {
	now := time.Date(2026, 12, 14, 15, 0, 0, 0, time.UTC)
	u, err := parseUsage([]byte("aviso previo\n"+usageReplyFixture), now)
	if err != nil {
		t.Fatal(err)
	}
	if len(u.Windows) != 5 || !u.ReadAt.Equal(now) {
		t.Fatalf("Usage = %+v", u)
	}
	g5, gw := u.Windows[0], u.Windows[1]
	if g5.Kind != domain.UsageFiveHours || g5.Scope != "Gemini" || g5.Minutes != 300 || int(g5.LeftPercent()) != 77 {
		t.Errorf("Gemini 5 h = %+v", g5)
	}
	if gw.Kind != domain.UsageWeek || gw.ResetsAt.Format(time.RFC3339) != "2026-12-19T23:53:30Z" {
		t.Errorf("Gemini semana = %+v", gw)
	}
	if c := u.Windows[3]; c.Scope != "Claude y GPT" || c.Kind != domain.UsageWeek || !c.ResetsAt.IsZero() || c.UsedPercent != 0 {
		t.Errorf("1970 = sin empezar: %+v", c)
	}
	if o := u.Windows[4]; o.Kind != domain.UsageOther || o.Scope != "Nuevos" || o.UsedPercent != 50 {
		t.Errorf("grupo y ventana desconocidos: %+v", o)
	}
}

func TestParseUsageRejects(t *testing.T) {
	for name, out := range map[string]string{
		"no es JSON":       "Error: algo",
		"llegó al modelo":  `{"status":"SUCCESS","num_turns":1,"response":"Tu uso es..."}`,
		"otra orden":       `{"num_turns":0,"command":{"name":"help","data":{}}}`,
		"sin límites":      `{"num_turns":0,"command":{"name":"usage","data":{"groups":[]}}}`,
		"orden con turnos": strings.Replace(usageReplyFixture, `"num_turns":0`, `"num_turns":2`, 1),
	} {
		if _, err := parseUsage([]byte(out), time.Now()); err == nil {
			t.Errorf("%s: debería fallar", name)
		}
	}
}

func TestVersionAtLeast(t *testing.T) {
	for v, want := range map[string]bool{"1.5.21": true, "1.5.30": true, "v1.6.0": true, "2.0": true, "1.5.20": false,
		"1.4.99": false, "1.5.21-beta": true, "": false, "x.y": false} {
		if got := versionAtLeast(v, minUsageVersion); got != want {
			t.Errorf("%q = %v", v, got)
		}
	}
}

// fakeUsageAgy escribe un agy de mentira que comprueba cómo se le llama: con
// una carpeta de datos temporal (nunca la de la cuenta), la llave copiada
// allí y el modo de archivo; deja un log y un historial donde le dicen.
func fakeUsageAgy(t *testing.T, version string) string {
	t.Helper()
	bin := filepath.Join(t.TempDir(), "agy")
	script := `#!/bin/sh
if [ "$1" = "--version" ]; then echo ` + version + `; exit 0; fi
dir=${1#--gemini_dir=}
case "$dir" in "$REAL_HOME"*) exit 7;; esac
[ "$AGY_CLI_FORCE_FILE_TOKEN_STORAGE" = 1 ] || exit 3
[ -f "$dir/antigravity-cli/antigravity-oauth-token" ] || exit 4
[ -z "$GEMINI_API_KEY" ] || exit 5
mkdir -p "$dir/antigravity-cli/log" && echo log > "$dir/antigravity-cli/log/cli.log" && echo h > "$dir/antigravity-cli/history.jsonl"
echo "$dir" > "$TRACE"
cat "$REPLY"
`
	if err := os.WriteFile(bin, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	return bin
}

func TestProbeUsageIsolated(t *testing.T) {
	home := filepath.Join(t.TempDir(), ".gemini-copysse-2")
	if err := os.MkdirAll(filepath.Join(home, "antigravity-cli"), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(home, "antigravity-cli", tokenFile), []byte(`{"token":{"access_token":"a"}}`), 0o600); err != nil {
		t.Fatal(err)
	}
	reply, trace := filepath.Join(t.TempDir(), "reply.json"), filepath.Join(t.TempDir(), "trace")
	if err := os.WriteFile(reply, []byte(usageReplyFixture), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("REAL_HOME", home)
	t.Setenv("REPLY", reply)
	t.Setenv("TRACE", trace)
	t.Setenv("GEMINI_API_KEY", "no-debe-pasar")
	acc := domain.Account{Tool: domain.ToolAgy, Name: "2", Home: home}
	u, err := (&Tool{Bin: fakeUsageAgy(t, "1.5.30")}).ProbeUsage(context.Background(), acc)
	if err != nil || len(u.Windows) != 5 {
		t.Fatalf("ProbeUsage = %+v, %v", u, err)
	}
	used, _ := os.ReadFile(trace)
	if dir := strings.TrimSpace(string(used)); dir == "" || pathExists(dir) {
		t.Errorf("la carpeta temporal %q debería estar borrada", dir)
	}
	entries, _ := os.ReadDir(filepath.Join(home, "antigravity-cli"))
	if len(entries) != 1 {
		t.Errorf("la carpeta de la cuenta debe quedar igual (solo la llave): %v", entries)
	}
	if _, err := (&Tool{Bin: fakeUsageAgy(t, "1.5.20")}).ProbeUsage(context.Background(), acc); err == nil ||
		!strings.Contains(err.Error(), "1.5.21") {
		t.Errorf("versión antigua: %v", err)
	}
	empty := domain.Account{Tool: domain.ToolAgy, Name: "3", Home: t.TempDir()}
	if _, err := (&Tool{Bin: fakeUsageAgy(t, "1.5.30")}).ProbeUsage(context.Background(), empty); err == nil {
		t.Error("una cuenta sin llave no se consulta")
	}
}

func pathExists(p string) bool {
	_, err := os.Stat(p)
	return err == nil
}
