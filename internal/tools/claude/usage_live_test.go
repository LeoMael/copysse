package claude

import (
	"context"
	"errors"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"copysse/internal/domain"
)

const liveUsageBody = `{"five_hour":{"utilization":100.0,"resets_at":"2026-12-14T18:29:59.834788+00:00"},
"seven_day":{"utilization":71.0,"resets_at":"2026-12-15T21:59:59+00:00"},"seven_day_opus":null,
"seven_day_sonnet":{"utilization":3.0,"resets_at":null},"extra_usage":{"is_enabled":false}}`

// fakeUsageServer contesta como /api/oauth/usage y apunta la petición.
func fakeUsageServer(status int, body string, got **http.Request) usageHTTP {
	return func(req *http.Request) (*http.Response, error) {
		*got = req
		return &http.Response{StatusCode: status, Body: io.NopCloser(strings.NewReader(body))}, nil
	}
}

func writeCreds(t *testing.T, dir, body string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, CredentialsFile), []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
}

func liveTool(do usageHTTP, now time.Time) *Tool {
	return &Tool{goos: "linux", usageHTTP: do, clock: func() time.Time { return now }}
}

func TestProbeUsageAsksServer(t *testing.T) {
	now := time.Date(2026, 12, 14, 15, 0, 0, 0, time.UTC)
	dir := t.TempDir()
	writeCreds(t, dir, `{"claudeAiOauth":{"accessToken":"sk-ant-oat01-abc","refreshToken":"r","expiresAt":`+
		`1797300000000,"scopes":["user:profile"]}}`)
	before, _ := os.ReadFile(filepath.Join(dir, CredentialsFile))
	var req *http.Request
	tool := liveTool(fakeUsageServer(200, liveUsageBody, &req), now)
	u, err := tool.ProbeUsage(context.Background(), domain.Account{Tool: domain.ToolClaude, Name: "2", Home: dir})
	if err != nil {
		t.Fatalf("ProbeUsage: %v", err)
	}
	if req.URL.String() != usageURL || req.Header.Get("Authorization") != "Bearer sk-ant-oat01-abc" ||
		req.Header.Get("anthropic-beta") != oauthBeta || req.Method != http.MethodGet {
		t.Errorf("petición = %s %s %v", req.Method, req.URL, req.Header)
	}
	if !u.ReadAt.Equal(now) || len(u.Windows) != 3 {
		t.Fatalf("Usage = %+v", u)
	}
	if w := u.Windows[0]; w.Kind != domain.UsageFiveHours || w.LeftPercent() != 0 || w.Minutes != 300 {
		t.Errorf("5 h = %+v", w)
	}
	if w := u.Windows[2]; w.Scope != "Sonnet" || w.UsedPercent != 3 {
		t.Errorf("Sonnet = %+v", w)
	}
	after, _ := os.ReadFile(filepath.Join(dir, CredentialsFile))
	if string(before) != string(after) {
		t.Error("las credenciales cambiaron: no se debe escribir nada")
	}
}

func TestProbeUsageNeverRefreshes(t *testing.T) {
	now := time.UnixMilli(1797300000000)
	dir := t.TempDir()
	// Caduca dentro de 10 s: ya no vale (margen expirySlack).
	writeCreds(t, dir, `{"claudeAiOauth":{"accessToken":"a","refreshToken":"r","expiresAt":"1797300010000"}}`)
	called := false
	tool := liveTool(func(*http.Request) (*http.Response, error) { called = true; return nil, errors.New("x") }, now)
	_, err := tool.ProbeUsage(context.Background(), domain.Account{Tool: domain.ToolClaude, Name: "2", Home: dir})
	if !errors.Is(err, ErrSessionExpired) || called {
		t.Errorf("err = %v, llamó al servidor = %v", err, called)
	}
}

func TestProbeUsageServerErrors(t *testing.T) {
	now := time.Date(2026, 12, 14, 15, 0, 0, 0, time.UTC)
	dir := t.TempDir()
	writeCreds(t, dir, `{"claudeAiOauth":{"accessToken":"secreto-123","refreshToken":"r","expiresAt":1797300000000}}`)
	cases := []struct {
		status int
		body   string
		want   string
	}{
		{401, `{}`, "caducó"},
		{403, `{}`, "no deja ver los límites"},
		{429, `{}`, "esperar"},
		{500, `oops`, "500"},
		{200, `no es json`, "no se entiende"},
		{200, `{"five_hour":null}`, "ningún límite"},
	}
	for _, c := range cases {
		var req *http.Request
		_, err := liveTool(fakeUsageServer(c.status, c.body, &req), now).
			ProbeUsage(context.Background(), domain.Account{Tool: domain.ToolClaude, Name: "2", Home: dir})
		if err == nil || !strings.Contains(err.Error(), c.want) || strings.Contains(err.Error(), "secreto-123") {
			t.Errorf("%d: err = %v, quería %q", c.status, err, c.want)
		}
	}
}

func TestProbeUsageWithoutSession(t *testing.T) {
	tool := liveTool(func(*http.Request) (*http.Response, error) { t.Fatal("no debe preguntar"); return nil, nil }, time.Now())
	_, err := tool.ProbeUsage(context.Background(), domain.Account{Tool: domain.ToolClaude, Name: "2", Home: t.TempDir()})
	if err == nil || !strings.Contains(err.Error(), "no hay credenciales") {
		t.Errorf("err = %v", err)
	}
}
