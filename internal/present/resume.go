package present

import (
	"regexp"
	"strings"

	"copysse/internal/app"
	"copysse/internal/domain"
	"copysse/internal/infra/text"
)

var (
	// psBare son los argumentos que PowerShell no interpreta y pueden ir sin comillas.
	psBare = regexp.MustCompile(`^[A-Za-z0-9_.-]+$`)
	// envKey es un nombre de variable de entorno seguro.
	envKey = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)
)

// ResumeLine es la línea para reanudar una sesión: entra en cwd (si no está
// vacía), fija las variables env (KEY=VALUE) y ejecuta argv, con las
// comillas de sh/bash/zsh o de PowerShell (incluidas las comillas
// tipográficas, que PowerShell también trata como comillas). Es la única
// rutina que cita estas líneas. Todo va saneado; las variables con un
// nombre no seguro se omiten. "" si argv está vacío.
func ResumeLine(cwd string, argv, env []string, sh domain.Shell) string {
	if len(argv) == 0 {
		return ""
	}
	if sh.IsPowerShell() {
		return psResume(cwd, argv, env)
	}
	parts := make([]string, 0, len(env)+len(argv))
	for _, kv := range env {
		if k, v, ok := splitEnv(kv); ok {
			parts = append(parts, k+"="+text.QuoteSh(san(v)))
		}
	}
	for _, a := range argv {
		parts = append(parts, text.QuoteSh(san(a)))
	}
	line := strings.Join(parts, " ")
	if cwd == "" {
		return line
	}
	return "cd " + text.QuoteSh(san(cwd)) + " && " + line
}

// psResume es ResumeLine para PowerShell: cd 'X'; $env:K = 'V'; & 'cmd' args.
func psResume(cwd string, argv, env []string) string {
	var stmts []string
	if cwd != "" {
		stmts = append(stmts, "cd "+text.QuotePS(san(cwd)))
	}
	for _, kv := range env {
		if k, v, ok := splitEnv(kv); ok {
			stmts = append(stmts, "$env:"+k+" = "+text.QuotePS(san(v)))
		}
	}
	call := psArg(argv[0])
	if !psBare.MatchString(san(argv[0])) {
		call = "& " + call
	}
	for _, a := range argv[1:] {
		call += " " + psArg(a)
	}
	return strings.Join(append(stmts, call), "; ")
}

// psArg deja a s sin comillas si PowerShell no lo interpreta; si no, la cita.
func psArg(s string) string {
	s = san(s)
	if psBare.MatchString(s) {
		return s
	}
	return text.QuotePS(s)
}

// splitEnv separa KEY=VALUE y exige un nombre seguro.
func splitEnv(kv string) (string, string, bool) {
	k, v, ok := strings.Cut(kv, "=")
	if !ok || !envKey.MatchString(k) {
		return "", "", false
	}
	return k, v, true
}

// ResumeHints dibuja las líneas para reanudar las sesiones importadas en la
// cuenta acc, para el shell sh.
func ResumeHints(hints []app.ResumeHint, acc domain.Account, sh domain.Shell) Lines {
	var lines []string
	for _, h := range hints {
		if l := ResumeLine(h.Cwd, h.Argv, h.Env, sh); l != "" {
			lines = append(lines, "  "+l)
		}
	}
	if len(lines) == 0 {
		return nil
	}
	out := info("", "Para reanudar:").add(KindInfo, lines...)
	if !acc.IsMain() {
		out = out.add(KindInfo, "("+san(acc.Launcher())+" es la función de shell de la cuenta "+san(acc.Name)+
			"; si no existe en tu shell: copysse shell-init --install)")
	}
	return out
}
