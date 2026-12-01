package secretscan

import (
	"bytes"
	"regexp"
	"slices"
	"strings"
)

// Un ejemplo evidente de la documentación no es un secreto. Solo lo es un
// valor que entero, de principio a fin, son palabras de relleno: con algo más
// (otra asignación pegada, letras y números al azar) cuenta como siempre.
var (
	fillerValue = regexp.MustCompile(`(?i)^(?:` +
		`(?:your|tu|su)(?:[_-][a-z]+)+[0-9]{0,3}` +
		`|your(?:api|access|secret|auth)?(?:key|token|secret|password)` +
		`|(?:insert|put|replace|enter|paste|add|pon|escribe|reemplaza)(?:[_-][a-z]+)+` +
		`|change[_-]?(?:me|this|it)[_-]?[0-9]{0,4}` +
		`|(?:example|ejemplo|dummy|placeholder|fake)(?:[_-][a-z]+)*[0-9]{0,3}` +
		`|[a-z]+(?:[_-][a-z]+)*[_-](?:here|aqui|placeholder|example|ejemplo)` +
		`)$`)
	blank = regexp.MustCompile(`(?i)^[x*._-]{8,}$`)
	// tokenHead es lo que da su forma a un token (ghp_…); detrás va el valor.
	tokenHead = regexp.MustCompile(`^(?:sk-ant-[a-z0-9]{2,8}-|sk-(?:proj|svcacct|admin)-|sk-|gh[pousr]_|github_pat_|glpat-|xox[bp]-|npm_|AIza|ya29\.)`)
	// awsExample es la llave de los ejemplos de AWS (AKIAIOSFODNN7EXAMPLE).
	awsExample = regexp.MustCompile(`^(?:AKIA|ASIA)[0-9A-Z]{9}EXAMPLE$`)
	fillerRun  = regexp.MustCompile(`(?i)x{8,}|\*{4,}`)
	wordCuts   = regexp.MustCompile(`[^a-z]+`)
)

// Topes de un ejemplo: el largo, el de cada palabra que no es de relleno y lo
// que puede acompañar a una tira de equis.
const (
	maxExample = 48
	maxWord    = 12
	maxExtra   = 8
)

// fillerWords son las palabras de un ejemplo.
var fillerWords = strings.Fields("your yours tu su my mi insert put replace enter paste add pon escribe reemplaza change changeme " +
	"me this it with por con example ejemplo dummy placeholder fake test sample demo here aqui goes right the el la key keys clave llave " +
	"token secret secreto password contrasena pass api apikey access auth client id value valor user usuario " +
	"yourkey yourtoken yoursecret yourpassword yourapikey youraccesskey youraccesstoken yoursecretkey yourauthtoken")

// isExample dice si v es un ejemplo evidente; token = lo que reconoció el
// buscador es el valor con su forma, no lo que sigue a un nombre.
func isExample(v []byte, token bool) bool {
	if token {
		return exampleToken(string(v))
	}
	s := string(bytes.TrimRight(v, "`,;:.)\\"))
	return blank.MatchString(s) || fillerValue.MatchString(s) && mostlyFiller(s)
}

// exampleToken: detrás de su cabecera, un token es casi todo relleno.
func exampleToken(v string) bool {
	v = strings.Trim(v, "\"'`=:;,()[]{}<> \t")
	if awsExample.MatchString(v) {
		return true
	}
	head := tokenHead.FindString(v)
	if head == "" {
		return false
	}
	rest := v[len(head):]
	run := 0
	for _, r := range fillerRun.FindAllString(rest, -1) {
		run += len(r)
	}
	if extra := len(rest) - run; run > extra && extra <= maxExtra {
		return true
	}
	return fillerValue.MatchString(rest) && mostlyFiller(rest)
}

// mostlyFiller: al menos la mitad de las letras de s son palabras de ejemplo,
// las demás palabras son cortas y todo junto, también.
func mostlyFiller(s string) bool {
	known, other := 0, 0
	for _, w := range wordCuts.Split(strings.ToLower(s), -1) {
		switch {
		case slices.Contains(fillerWords, w):
			known += len(w)
		case len(w) > maxWord:
			return false
		default:
			other += len(w)
		}
	}
	return len(s) <= maxExample && known >= other
}
