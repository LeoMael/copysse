package agy

import (
	"context"
	"fmt"
	"io"
	"net/url"
	"os"
	"regexp"
	"strconv"
	"strings"
	"time"

	"copysse/internal/app"
	"copysse/internal/domain"
	"copysse/internal/infra/sys"
)

var loginURL = regexp.MustCompile(`https://[^\s<>"']+`)

func (t *Tool) bin() string {
	if t.Bin != "" {
		return t.Bin
	}
	return "agy"
}

func supportsAccounts(version string) bool {
	parts := strings.Split(strings.TrimPrefix(version, "v"), ".")
	if len(parts) != 3 {
		return false
	}
	n := make([]int, 3)
	for i, p := range parts {
		v, e := strconv.Atoi(p)
		if e != nil {
			return false
		}
		n[i] = v
	}
	return n[0] > 1 || n[0] == 1 && (n[1] > 5 || n[1] == 5 && n[2] >= 16)
}

// LoginAuto uses agy's own OAuth flow; no custom Google client or token
// exchange is involved. The native main account is left to agy itself.
func (t *Tool) LoginAuto(ctx context.Context, acc domain.Account, ui app.TokenFlowUI) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Minute)
	defer cancel()
	if acc.IsMain() {
		return "", fmt.Errorf("abre agy para usar la cuenta principal, o crea una cuenta adicional para iniciar sesión de forma aislada: %w", app.ErrFallback)
	}
	v, ok := t.Detect(ctx)
	if !ok || !supportsAccounts(v) {
		return "", fmt.Errorf("las cuentas aisladas necesitan Antigravity CLI 1.5.16 o posterior; actualiza agy")
	}
	lc := t.AccountLaunch(acc)
	env := append([]string{}, lc.Env...)
	env = append(env, "ANTIGRAVITY_REMOTE_OOB_AUTH=1", "TERM=xterm-256color", "NO_COLOR=1", "COLUMNS=512", "LINES=50")
	c := sys.Cmd{Bin: t.bin(), Args: []string{"acp", "--gemini-dir=" + acc.Home, "--login"}, Env: env, Unset: lc.Unset, Dir: os.TempDir(), Timeout: 10 * time.Minute}
	ui.Progress(ctx, "Iniciando sesión de Google para esta cuenta de Antigravity…")
	flow := loginFlow{ctx: ctx, ui: ui}
	err := t.Runner.RunPTY(ctx, c, flow.handle)
	if ctx.Err() != nil {
		return "", ctx.Err()
	}
	if err != nil {
		return "", fmt.Errorf("no se completó el inicio de sesión de Antigravity; puedes abrir %s en una terminal: %w", acc.Launcher(), app.ErrFallback)
	}
	st, err := t.Status(ctx, acc)
	if err != nil || !st.LoggedIn {
		return "", fmt.Errorf("Antigravity terminó sin guardar una sesión reconocible en esta cuenta: %w", app.ErrFallback)
	}
	return st.Email, nil
}

type loginFlow struct {
	ctx   context.Context
	ui    app.TokenFlowUI
	buf   string
	shown string
	asks  int
}

func (f *loginFlow) handle(chunk string, in io.Writer) error {
	f.buf += chunk
	if len(f.buf) > 65536 {
		f.buf = f.buf[len(f.buf)-65536:]
	}
	if err := f.scanURLs(); err != nil {
		return err
	}
	return f.handlePrompt(in)
}

func (f *loginFlow) scanURLs() error {
	for _, m := range loginURL.FindAllStringIndex(f.buf, -1) {
		if m[1] == len(f.buf) {
			continue
		}
		raw := strings.TrimRight(f.buf[m[0]:m[1]], ".,;)]")
		if !trustedLoginURL(raw) || raw == f.shown {
			continue
		}
		if err := f.ui.OpenURL(f.ctx, raw); err != nil {
			return err
		}
		f.shown = raw
	}
	return nil
}

func trustedLoginURL(raw string) bool {
	u, err := url.Parse(raw)
	if err != nil || len(raw) > 8192 || u.User != nil || u.Scheme != "https" {
		return false
	}
	switch strings.ToLower(u.Hostname()) {
	case "accounts.google.com", "antigravity.google", "antigravity.google.com":
		return true
	}
	return false
}

func (f *loginFlow) handlePrompt(in io.Writer) error {
	low := strings.ToLower(f.buf)
	if f.shown == "" || !strings.Contains(low, "paste the authorization code") || !strings.Contains(low, "press enter:") {
		return nil
	}
	if f.asks >= 3 {
		return fmt.Errorf("demasiados intentos de inicio de sesión")
	}
	f.asks++
	f.buf = ""
	code, err := f.ui.Input(f.ctx, "Pega el código de autorización o la URL final que muestra Google.", true)
	if err != nil {
		return err
	}
	code = strings.TrimSpace(code)
	if code == "" || len(code) > 8192 || strings.ContainsAny(code, "\r\n\x00\x1b") {
		return fmt.Errorf("el código de autorización no es válido")
	}
	_, err = io.WriteString(in, code+"\r")
	return err
}
