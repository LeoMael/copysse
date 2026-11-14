//go:build !windows

package claude

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"copysse/internal/app"
	"copysse/internal/domain"
)

// fakeFlowUI contesta como lo haría la CLI o la app de escritorio y guarda
// todo lo que recibe (para comprobar que ningún texto lleva el token).
type fakeFlowUI struct {
	mu       sync.Mutex
	urls     []string
	prompts  []string
	progress []string
	code     string // "" = Input espera a que se retire la pregunta
	inputErr error
}

func (f *fakeFlowUI) OpenURL(_ context.Context, url string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.urls = append(f.urls, url)
	return nil
}

func (f *fakeFlowUI) Input(ctx context.Context, prompt string, secret bool) (string, error) {
	f.mu.Lock()
	f.prompts = append(f.prompts, prompt)
	code, ierr := f.code, f.inputErr
	f.mu.Unlock()
	if !secret {
		return "", errors.New("el código debe pedirse como secreto")
	}
	if ierr != nil {
		return "", ierr
	}
	if code == "" {
		<-ctx.Done()
		return "", ctx.Err()
	}
	return code, nil
}

func (f *fakeFlowUI) Progress(_ context.Context, text string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.progress = append(f.progress, text)
}

// shown es todo lo que la UI recibió como texto.
func (f *fakeFlowUI) shown() string {
	f.mu.Lock()
	defer f.mu.Unlock()
	return strings.Join(append(append(append([]string{}, f.urls...), f.prompts...), f.progress...), "\n")
}

// fakeSetupClaude escribe un `claude` falso (sh) que imita setup-token: muestra
// la URL, pide el código, lo lee y muestra un token falso. Nunca se ejecuta
// el `claude` real.
func fakeSetupClaude(t *testing.T, body string) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "claude")
	script := "#!/bin/sh\n[ \"$1\" = setup-token ] || exit 9\n" + body
	if err := os.WriteFile(p, []byte(script), 0o700); err != nil {
		t.Fatal(err)
	}
	return p
}

const fakeSetupPrompt = `printf '\033[?25lOpening browser to sign in…\r\nBrowser didn'"'"'t open? Use the url below to sign in:\r\n\r\n'
printf '\033]8;;https://claude.ai/oauth/authorize?code=true&client_id=abc\033\\https://claude.ai/oauth/authorize?code=true&client_id=abc\033]8;;\033\\\r\n\r\n'
printf 'Paste code here if prompted > '
`

const fakeSetupToken = `printf '\r\n\033[32m✓ Long-lived authentication token created successfully!\033[39m\r\n\r\nYour OAuth token (valid for 1 year):\r\n\r\n%s\r\n\r\nStore this token securely.\r\n' "` + fakeTok + `"
`

func autoTool(t *testing.T, bin string) *Tool {
	t.Helper()
	isolate(t)
	tool := newTestTool(t, nil)
	tool.opt.Bin = bin
	return tool
}

func TestGenerateTokenAutoWithCode(t *testing.T) {
	bin := fakeSetupClaude(t, fakeSetupPrompt+`read code
[ "$code" = "CODIGO-123" ] || { echo "Invalid code: [$code]"; exit 1; }
[ "$TERM" = xterm-256color ] && [ "$COLUMNS" = 512 ] || { echo "entorno"; exit 2; }
`+fakeSetupToken)
	ui := &fakeFlowUI{code: "CODIGO-123"}
	tok, err := autoTool(t, bin).GenerateTokenAuto(context.Background(), domain.Account{Tool: domain.ToolClaude, Name: "default"}, ui)
	if err != nil || tok != fakeTok {
		t.Fatalf("GenerateTokenAuto = %q, %v\n%s", tok, err, ui.shown())
	}
	if len(ui.urls) != 1 || ui.urls[0] != "https://claude.ai/oauth/authorize?code=true&client_id=abc" {
		t.Errorf("urls = %q", ui.urls)
	}
	if len(ui.prompts) != 1 {
		t.Errorf("prompts = %q", ui.prompts)
	}
	if s := ui.shown(); strings.Contains(s, "sk-ant") || strings.Contains(s, "CODIGO-123") {
		t.Errorf("la UI recibió un secreto:\n%s", s)
	}
}

// TestGenerateTokenAutoNoCode: si Claude sigue solo (el navegador volvió a
// él), la pregunta del código se retira y se devuelve el token.
func TestGenerateTokenAutoNoCode(t *testing.T) {
	bin := fakeSetupClaude(t, fakeSetupPrompt+"sleep 1\n"+fakeSetupToken)
	ui := &fakeFlowUI{}
	tok, err := autoTool(t, bin).GenerateTokenAuto(context.Background(), domain.Account{}, ui)
	if err != nil || tok != fakeTok {
		t.Fatalf("GenerateTokenAuto = %q, %v", tok, err)
	}
}

func TestGenerateTokenAutoFallback(t *testing.T) {
	tests := []struct {
		name string
		body string
	}{
		{"termina sin token", fakeSetupPrompt + "echo 'Something went wrong'\n"},
		{"código de error", "echo 'Error: not logged in'; exit 1\n"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ui := &fakeFlowUI{}
			_, err := autoTool(t, fakeSetupClaude(t, tt.body)).GenerateTokenAuto(context.Background(), domain.Account{}, ui)
			if !errors.Is(err, app.ErrFallback) {
				t.Fatalf("err = %v", err)
			}
			if strings.Contains(err.Error(), "Something") || strings.Contains(err.Error(), "logged") {
				t.Errorf("el error repite la salida: %v", err)
			}
		})
	}
}

func TestGenerateTokenAutoTimeout(t *testing.T) {
	tool := autoTool(t, fakeSetupClaude(t, fakeSetupPrompt+"sleep 30\n"))
	tool.autoTimeout = 500 * time.Millisecond
	_, err := tool.GenerateTokenAuto(context.Background(), domain.Account{}, &fakeFlowUI{})
	if !errors.Is(err, app.ErrFallback) || !strings.Contains(err.Error(), "llave") {
		t.Fatalf("err = %v", err)
	}
}

// TestGenerateTokenAutoInputFails: si el usuario cancela la pregunta, se
// detiene Claude y vuelve ese error (sin fallback).
func TestGenerateTokenAutoInputFails(t *testing.T) {
	boom := errors.New("cancelado por el usuario")
	ui := &fakeFlowUI{inputErr: boom}
	_, err := autoTool(t, fakeSetupClaude(t, fakeSetupPrompt+"sleep 30\n")).GenerateTokenAuto(context.Background(), domain.Account{}, ui)
	if !errors.Is(err, boom) || errors.Is(err, app.ErrFallback) {
		t.Fatalf("err = %v", err)
	}
}

func TestGenerateTokenAutoCancel(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	ui := &fakeFlowUI{}
	go func() {
		time.Sleep(300 * time.Millisecond)
		cancel()
	}()
	_, err := autoTool(t, fakeSetupClaude(t, fakeSetupPrompt+"sleep 30\n")).GenerateTokenAuto(ctx, domain.Account{}, ui)
	if !errors.Is(err, context.Canceled) || errors.Is(err, app.ErrFallback) {
		t.Fatalf("err = %v", err)
	}
}

func TestGenerateTokenAutoNotInstalled(t *testing.T) {
	_, err := autoTool(t, "copysse-claude-no-existe").GenerateTokenAuto(context.Background(), domain.Account{}, &fakeFlowUI{})
	if err == nil || errors.Is(err, app.ErrFallback) || !strings.Contains(err.Error(), "PATH") {
		t.Fatalf("err = %v", err)
	}
}
