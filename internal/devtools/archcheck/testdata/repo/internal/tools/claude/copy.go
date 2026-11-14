package claude

import "strings"

func New() {}

// Join tiene 16 líneas y se repite en codex con otros nombres.
func Join(parts []string, sep string) string {
	out := ""
	for i, p := range parts {
		if p == "" {
			continue
		}
		if i > 0 {
			out += sep
		}
		out += strings.TrimSpace(p)
	}
	if out == "" {
		return "vacío"
	}
	return out
}

// Short tiene 12 líneas: por debajo del umbral, no cuenta.
func Short(xs []int) int {
	n := 0
	for _, x := range xs {
		if x > 0 {
			n += x
		}
	}
	if n > 100 {
		return 100
	}
	return n
}
