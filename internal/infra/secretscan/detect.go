// Package secretscan busca posibles secretos en lo que va a salir hacia un
// grupo (docs/SERVIDOR.md §4.3): claves de Anthropic, OpenAI, GitHub, AWS y
// Slack, llaves privadas, asignaciones ALGO_TOKEN=/ALGO_KEY= y lecturas de
// archivos .env. Solo cuenta líneas y dice de qué tipo: nunca guarda,
// devuelve, registra ni compara el texto que casó con nada.
package secretscan

import (
	"bytes"
	"regexp"

	"copysse/internal/domain"
)

// detector reconoce un tipo de secreto en una línea. hints son textos que
// la línea tiene que contener para molestarse en mirar la expresión (uno
// basta); valid, si no es nil, descarta coincidencias que no lo son.
type detector struct {
	kind  string
	hints [][]byte
	re    *regexp.Regexp
	valid func(m [][]byte) bool
	// hide es lo que Redact tapa (nil = la coincidencia entera de re;
	// nothing en los que no son un valor, como leer un .env).
	hide *regexp.Regexp
}

var detectors = []detector{
	{kind: domain.SecretAnthropic, hints: hints("sk-ant-"), re: regexp.MustCompile(`sk-ant-[A-Za-z0-9_-]{20,}`)},
	{kind: domain.SecretOpenAI, hints: hints("sk-"), re: regexp.MustCompile(`(?:^|[^A-Za-z0-9_-])sk-([A-Za-z0-9_-]{20,})`),
		valid: func(m [][]byte) bool { return !bytes.HasPrefix(m[1], []byte("ant-")) },
		hide:  regexp.MustCompile(`sk-[A-Za-z0-9_-]{20,}`)},
	{kind: domain.SecretGitHub, hints: hints("ghp_", "gho_", "ghu_", "ghs_", "ghr_", "github_pat_"),
		re: regexp.MustCompile(`(?:gh[pousr]_[A-Za-z0-9]{30,}|github_pat_[A-Za-z0-9_]{30,})`)},
	{kind: domain.SecretAWS, hints: hints("AKIA", "ASIA"), re: regexp.MustCompile(`(?:^|[^A-Z0-9])(?:AKIA|ASIA)[0-9A-Z]{16}(?:$|[^A-Z0-9])`),
		hide: regexp.MustCompile(`(?:AKIA|ASIA)[0-9A-Z]{16}`)},
	{kind: domain.SecretPrivateKey, hints: hints("-----BEGIN"), re: regexp.MustCompile(`-----BEGIN [A-Z0-9 ]*PRIVATE KEY`),
		hide: regexp.MustCompile(`-----BEGIN [A-Z0-9 ]*PRIVATE KEY[\s\S]*?(?:-----END [A-Z0-9 ]*PRIVATE KEY-----|$)`)},
	{kind: domain.SecretSlack, hints: hints("xoxb-", "xoxp-"), re: regexp.MustCompile(`xox[bp]-[A-Za-z0-9-]{10,}`)},
	{kind: domain.SecretAssignment, hints: hints("_TOKEN", "_KEY", "_SECRET", "_PASSWORD"),
		re: regexp.MustCompile(`[A-Z][A-Z0-9_]*_(?:TOKEN|KEY|SECRET|PASSWORD)[ \t]*=[ \t]*["']?[^\s"'$\\{}<>]{8,}`),
		// Al tapar no se vuelve a tapar lo ya tapado (ALGO_KEY=[posible secreto]).
		hide: regexp.MustCompile(`[A-Z][A-Z0-9_]*_(?:TOKEN|KEY|SECRET|PASSWORD)[ \t]*=[ \t]*["']?[^\s"'$\\{}<>\[]{8,}`)},
	{kind: domain.SecretDotEnv, hints: hints(".env"),
		re:    regexp.MustCompile(`(?:^|[\s/"'=(:])\.env(\.[A-Za-z0-9_-]+)?(?:$|[\s"'),;:\\])`),
		valid: func(m [][]byte) bool { return !exampleEnv[string(m[1])] }, hide: nothing},
}

// nothing marca un detector que no tapa nada (no es un valor).
var nothing = regexp.MustCompile(`$^`)

// hidden es lo que deja Redact en lugar de un posible secreto.
const hidden = "[posible secreto]"

// Redact tapa en s los posibles secretos (para enseñar un título o el
// primer mensaje sin su valor). Lo que queda nunca trae lo que casó. Como s
// puede venir recortado (el primer mensaje se guarda con 200 runas), un
// trozo del final que empieza por una pista también se tapa: un secreto
// partido por el corte ya no casa con su expresión (B2 de la fase 2).
func Redact(s string) string {
	for _, d := range detectors {
		re := d.hide
		if re == nil {
			re = d.re
		}
		if re != nothing && d.hinted([]byte(s)) {
			s = re.ReplaceAllString(s, hidden)
		}
	}
	return cutTail.ReplaceAllString(s, hidden)
}

// cutTail es un posible secreto cortado al final de un texto recortado: una
// pista de los detectores (o una asignación ALGO_TOKEN=) y lo que la sigue
// sin espacios hasta el final.
var cutTail = regexp.MustCompile(`(?:sk-|gh[pousr]_|github_pat_|AKIA|ASIA|xox[bp]-|-----BEGIN|` +
	`[A-Z][A-Z0-9_]*_(?:TOKEN|KEY|SECRET|PASSWORD)[ \t]*=)[^\s]*$`)

// exampleEnv son plantillas de .env, que no llevan secretos.
var exampleEnv = map[string]bool{".example": true, ".sample": true, ".template": true, ".dist": true, ".defaults": true}

func hints(ss ...string) [][]byte {
	out := make([][]byte, len(ss))
	for i, s := range ss {
		out[i] = []byte(s)
	}
	return out
}

// kinds son los tipos de secreto que aparecen en line (cada uno una vez).
func kinds(line []byte, found func(kind string)) {
	for _, d := range detectors {
		if d.matches(line) {
			found(d.kind)
		}
	}
}

func (d detector) matches(line []byte) bool {
	if !d.hinted(line) {
		return false
	}
	if d.valid == nil {
		return d.re.Match(line)
	}
	for _, m := range d.re.FindAllSubmatch(line, -1) {
		if d.valid(m) {
			return true
		}
	}
	return false
}

func (d detector) hinted(line []byte) bool {
	for _, h := range d.hints {
		if bytes.Contains(line, h) {
			return true
		}
	}
	return false
}
