package claude

import (
	"context"
	"errors"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"copysse/internal/app"
	"copysse/internal/domain"
)

// TestErrorsCarrySteps: los errores que proponen un paso siguiente llevan,
// además del texto para la terminal (con sus comandos), lo que pasó sin la
// pista y los pasos como datos (present los escribe para el escritorio).
func TestErrorsCarrySteps(t *testing.T) {
	base := isolate(t)
	fakeClaude(t)
	tokens := newTokens()
	tool := newTestTool(t, tokens)
	ctx := context.Background()
	w := domain.Account{Tool: domain.ToolClaude, Name: "w", Home: filepath.Join(base, "home", ".claude-w"), Command: "claude-w"}

	_, _, noTok := tool.Export(ctx, w, domain.AuthToken)
	_ = tokens.SetToken(ctx, domain.ToolClaude, "w", "347 caracteres de otra cosa\nsegunda línea")
	_, _, badTok := tool.Export(ctx, w, domain.AuthToken)
	_, pasted := tool.ExtractToken("esto no es una llave")
	login := tool.loginError(w, errors.New("exit status 1"))
	tests := []struct {
		name  string
		err   error
		cli   string
		steps []app.NextStep
	}{
		{"exportar sin llave", noTok, "copysse auth token setup --account w", []app.NextStep{app.StepNewToken}},
		{"exportar llave no válida", badTok, "copysse account login w",
			[]app.NextStep{app.StepForgetBadToken, app.StepLogin, app.StepNewToken}},
		{"pegar algo que no es la llave", pasted, "`claude setup-token`", []app.NextStep{app.StepRecopyToken, app.StepAutoToken}},
		{"iniciar sesión a mano", login, "ejecuta `claude-w` y escribe /login", []app.NextStep{app.StepLogin, app.StepNewToken}},
	}
	for _, tt := range tests {
		var he *app.HintError
		switch {
		case tt.err == nil || !errors.As(tt.err, &he):
			t.Errorf("%s: sin HintError: %v", tt.name, tt.err)
		case !strings.Contains(tt.err.Error(), tt.cli):
			t.Errorf("%s: la CLI perdió su pista %q: %v", tt.name, tt.cli, tt.err)
		case !slices.Equal(he.Steps, tt.steps):
			t.Errorf("%s: pasos %v, quiero %v", tt.name, he.Steps, tt.steps)
		case strings.Contains(he.Base, "copysse ") || strings.Contains(he.Base, "/login") || he.Base == "" ||
			strings.HasSuffix(he.Base, "."):
			t.Errorf("%s: Base con comandos o mal terminada: %q", tt.name, he.Base)
		case strings.Contains(he.Base, "otra cosa"):
			t.Errorf("%s: Base repite lo guardado: %q", tt.name, he.Base)
		}
	}
	if !errors.Is(login, app.ErrFallback) {
		t.Error("el inicio de sesión a mano perdió ErrFallback")
	}
}
