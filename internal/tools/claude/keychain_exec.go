package claude

// Secretos y argv: `security add-generic-password` solo acepta la contraseña
// en argv (-w/-X), y argv lo ve cualquiera con `ps`. Por eso se ejecuta
// `security -i` (modo interactivo) y la orden completa, con la contraseña en
// hexadecimal (-X), se escribe por stdin: en argv solo aparece "-i". La
// lectura (`find-generic-password -w`) devuelve el secreto por stdout. Nunca
// se registra ni se muestra el valor, ni la salida de `security -i`.

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"sort"
	"strings"

	"copysse/internal/infra/sys"
)

// run ejecuta k.bin con k.runner. err solo si no se pudo ejecutar; el
// código de salida va aparte. stdin puede ser nil.
func (k keychain) run(ctx context.Context, stdin []byte, args ...string) (stdout, stderr []byte, code int, err error) {
	c := sys.Cmd{Bin: k.bin, Args: args, Timeout: k.timeout}
	if stdin != nil {
		c.Stdin = bytes.NewReader(stdin)
	}
	out, err := k.runner.Run(ctx, c)
	switch {
	case err == nil:
		return out.Stdout, out.Stderr, out.ExitCode, nil
	case errors.Is(err, sys.ErrTimeout):
		return nil, nil, 0, errors.New("`security` tardó demasiado (¿espera que desbloquees el Llavero?)")
	}
	return nil, nil, 0, fmt.Errorf("Llavero: %w", err)
}

// lookup busca una entrada genérica por servicio y devuelve su cuenta.
// `find-generic-password` sin -w ni -g solo imprime metadatos.
func (k keychain) lookup(ctx context.Context, service string) (account string, ok bool, err error) {
	out, stderr, code, err := k.run(ctx, nil, "find-generic-password", "-s", service)
	if err != nil {
		return "", false, err
	}
	switch code {
	case 0:
	case errSecItemNotFound:
		return "", false, nil
	default:
		return "", false, fmt.Errorf("`security find-generic-password` terminó con código %d: %s", code, brief(stderr))
	}
	for _, r := range parseKeychainRecords(out) {
		if r.Service == service {
			return r.Account, true, nil
		}
	}
	return "", true, nil
}

// listServices lista los servicios de las contraseñas genéricas cuyo nombre
// empieza por "Claude Code" (`dump-keychain` sin -d: solo metadatos).
func (k keychain) listServices(ctx context.Context) ([]string, error) {
	out, stderr, code, err := k.run(ctx, nil, "dump-keychain")
	if err != nil {
		return nil, err
	}
	if code != 0 {
		return nil, fmt.Errorf("`security dump-keychain` terminó con código %d: %s", code, brief(stderr))
	}
	seen := map[string]bool{}
	var list []string
	for _, r := range parseKeychainRecords(out) {
		if r.Class == "genp" && strings.HasPrefix(r.Service, keychainListPrefix) && !seen[r.Service] {
			seen[r.Service] = true
			list = append(list, r.Service)
		}
	}
	sort.Strings(list)
	return list, nil
}

// securityQuote entrecomilla un argumento para una orden de `security -i`.
// Se rechazan comillas, barras invertidas y caracteres de control para no
// depender de cómo los interpreta.
func securityQuote(s string) (string, error) {
	if s == "" || strings.ContainsAny(s, "\"\\") || strings.IndexFunc(s, func(r rune) bool { return r < 0x20 || r == 0x7f }) >= 0 {
		return "", fmt.Errorf("nombre no admitido para el Llavero: %q", s)
	}
	return `"` + s + `"`, nil
}

// brief recorta la salida de error de security para un mensaje.
func brief(b []byte) string {
	s := strings.TrimSpace(string(b))
	if len(s) > 200 {
		s = s[:200] + "…"
	}
	if s == "" {
		s = "sin detalles"
	}
	return s
}
