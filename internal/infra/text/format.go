package text

import "fmt"

// Trunc recorta s a como mucho n runas; si recorta, la última es "…".
// Con n <= 0 devuelve "".
func Trunc(s string, n int) string {
	if n <= 0 {
		return ""
	}
	r := []rune(s)
	if len(r) <= n {
		return s
	}
	return string(r[:n-1]) + "…"
}

// HumanSize formatea n bytes en B, KB, MB o GB (base 1024).
func HumanSize(n int64) string {
	const k = 1024
	switch {
	case n >= k*k*k:
		return fmt.Sprintf("%.1f GB", float64(n)/(k*k*k))
	case n >= k*k:
		return fmt.Sprintf("%.1f MB", float64(n)/(k*k))
	case n >= k:
		return fmt.Sprintf("%.0f KB", float64(n)/k)
	}
	return fmt.Sprintf("%d B", n)
}

// Plural devuelve one si n es 1 y many en otro caso, para concordar en
// singular o plural ("1 sesión abierta", "2 sesiones abiertas").
func Plural(n int, one, many string) string {
	if n == 1 {
		return one
	}
	return many
}

// Pluralf es Plural con formato: one y many llevan un %d que recibe n.
func Pluralf(n int, one, many string) string {
	return fmt.Sprintf(Plural(n, one, many), n)
}
