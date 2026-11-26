package handoff

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"time"

	"copysse/internal/app"
	"copysse/internal/infra/sys"
	"copysse/internal/infra/text"
)

// runtimeCmds es la orden (fija) que da la versión de cada entorno: nunca
// se arma con texto que venga de fuera.
var runtimeCmds = map[string]string{
	"node": "node --version", "go": "go version", "python3": "python3 --version",
	"cargo": "cargo --version", "ruby": "ruby --version",
}

// Runtimes es app.RuntimeProber: cada versión con la shell de login (su
// PATH es el que verá el agente).
type Runtimes struct{ Runner sys.Runner }

var _ app.RuntimeProber = Runtimes{}

// Versions da la primera línea de la versión de cada entorno conocido de
// names ("" si no está).
func (r Runtimes) Versions(ctx context.Context, names []string) map[string]string {
	out := map[string]string{}
	for _, n := range names {
		cmd, ok := runtimeCmds[n]
		if !ok {
			continue
		}
		res, err := r.Runner.Run(ctx, sys.Cmd{Bin: loginShell(), Args: []string{"-lc", cmd}, Timeout: 15 * time.Second,
			MaxOutput: 4 << 10})
		v := ""
		if err == nil && res.ExitCode == 0 {
			v = strings.TrimSpace(strings.SplitN(string(res.Stdout), "\n", 2)[0])
		}
		out[n] = text.Trunc(text.Sanitize(v), 80)
	}
	return out
}

// loginShell es la shell del usuario si es de la familia sh (para -lc); si
// no, /bin/sh.
func loginShell() string {
	sh := os.Getenv("SHELL")
	switch filepath.Base(sh) {
	case "sh", "bash", "zsh", "dash", "ksh", "ash":
		if filepath.IsAbs(sh) {
			return sh
		}
	}
	return "/bin/sh"
}

// mergeEnv es base con las variables de extra (KEY=VALUE), que ganan.
func mergeEnv(base, extra []string) []string {
	drop := map[string]bool{}
	for _, kv := range extra {
		k, _, _ := strings.Cut(kv, "=")
		drop[k] = true
	}
	out := make([]string, 0, len(base)+len(extra))
	for _, kv := range base {
		if k, _, _ := strings.Cut(kv, "="); !drop[k] {
			out = append(out, kv)
		}
	}
	return append(out, extra...)
}
