package ui

import (
	"os"
	"path/filepath"
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"copysse/internal/infra/text"
)

// san pasa por text.Sanitize todo texto no confiable (títulos y prompts de
// sesiones, manifiestos de paquetes, rutas, mensajes de error…).
func san(s string) string { return text.Sanitize(s) }

// sanErr convierte un error en una sola línea segura para la terminal.
func sanErr(err error) string {
	if err == nil {
		return ""
	}
	lines := strings.Split(err.Error(), "\n")
	for i, l := range lines {
		lines[i] = san(l)
	}
	return strings.Join(lines, " / ")
}

// clip recorta una línea (con o sin estilos) al ancho w.
func clip(s string, w int) string {
	if w <= 0 {
		return ""
	}
	return ansi.Truncate(s, w, "…")
}

// pad recorta o rellena con espacios hasta el ancho w exacto.
func pad(s string, w int) string {
	s = clip(s, w)
	if n := lipgloss.Width(s); n < w {
		s += strings.Repeat(" ", w-n)
	}
	return s
}

// wrap parte un texto (ya saneado) en líneas de como mucho w columnas.
func wrap(s string, w int) []string {
	if w < 10 {
		w = 10
	}
	return wordWrap(s, w)
}

// wrapIndent parte s (ya saneado) en líneas de ancho w, todas con el prefijo
// indent. Se usa para lo que hay que poder copiar entero (comandos, rutas).
func wrapIndent(s, indent string, w int) []string {
	parts := wrap(s, w-lipgloss.Width(indent))
	for i := range parts {
		parts[i] = indent + parts[i]
	}
	return parts
}

// wrapKeep parte una línea conservando su sangría inicial en las siguientes.
func wrapKeep(s string, w int) []string {
	body := strings.TrimLeft(s, " ")
	indent := s[:len(s)-len(body)]
	if body == "" {
		return []string{""}
	}
	return wrapIndent(body, indent, w)
}

// wordWrap parte texto plano solo por espacios (nunca por guiones, para no
// romper opciones como --resume); una palabra más larga que w se corta.
func wordWrap(s string, w int) []string {
	var lines []string
	cur, curW := "", 0
	for _, word := range strings.Fields(s) {
		ww := lipgloss.Width(word)
		for ww > w { // palabra más larga que la línea
			if curW > 0 {
				lines = append(lines, cur)
				cur, curW = "", 0
			}
			head := ansi.Truncate(word, w, "")
			lines = append(lines, head)
			word = word[len(head):]
			ww = lipgloss.Width(word)
		}
		switch {
		case curW == 0:
			cur, curW = word, ww
		case curW+1+ww <= w:
			cur, curW = cur+" "+word, curW+1+ww
		default:
			lines = append(lines, cur)
			cur, curW = word, ww
		}
	}
	if curW > 0 || len(lines) == 0 {
		lines = append(lines, cur)
	}
	return lines
}

// errLines muestra un error (saneado) partido al ancho w.
func errLines(prefix string, err error, w int) []string {
	var out []string
	for i, l := range wrap(prefix+sanErr(err), w) {
		if i > 0 {
			l = "  " + l
		}
		out = append(out, stErr.Render(l))
	}
	return out
}

// expandHome cambia un "~/" inicial por la carpeta personal (lo hace la shell
// en la CLI; en un campo de texto hay que hacerlo a mano).
func expandHome(p string) string {
	p = strings.TrimSpace(p)
	if p == "~" || strings.HasPrefix(p, "~/") || strings.HasPrefix(p, `~\`) {
		if home, err := os.UserHomeDir(); err == nil {
			return filepath.Join(home, p[1:])
		}
	}
	return p
}

// absPath es la ruta escrita en un campo, con "~" expandido y absoluta (sin
// tocar el disco). "" si está vacía.
func absPath(v string) string {
	p := expandHome(v)
	if p == "" {
		return ""
	}
	if abs, err := filepath.Abs(p); err == nil {
		return abs
	}
	return p
}

// shellArg pone comillas de sh si hacen falta (comando equivalente de la CLI).
func shellArg(s string) string { return text.QuoteSh(san(s)) }

// isYes indica si la tecla confirma (s/S/y/Y). Enter nunca confirma: así dos
// Enter seguidos no se saltan una confirmación de seguridad.
func isYes(k string) bool { return k == "s" || k == "S" || k == "y" || k == "Y" }

// isNo indica si la tecla rechaza una confirmación.
func isNo(k string) bool { return k == "n" || k == "N" || k == "esc" }

func check(b bool) string {
	if b {
		return "[x]"
	}
	return "[ ]"
}

// moveCursor aplica una tecla de movimiento a un cursor sobre n elementos.
func moveCursor(cur, n int, key string) int {
	switch key {
	case "up", "k":
		cur--
	case "down", "j":
		cur++
	case "pgup":
		cur -= 10
	case "pgdown":
		cur += 10
	case "home", "g":
		cur = 0
	case "end", "G":
		cur = n - 1
	}
	if cur >= n {
		cur = n - 1
	}
	if cur < 0 {
		cur = 0
	}
	return cur
}
