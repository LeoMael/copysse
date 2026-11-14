package claude

import (
	"net/url"
	"regexp"
	"strings"

	"copysse/internal/infra/text"
)

// Lectura de la salida de `claude setup-token` (EXPERIMENTAL: el formato no
// está documentado). Son funciones puras sobre el texto ya limpio
// (text.TermCleaner); las prueba token_auto_parse_test.go con salidas de
// ejemplo.

var (
	// tokenRe es la forma de los tokens de larga duración de Claude.
	tokenRe = regexp.MustCompile(`sk-ant-oat\d{2}-[A-Za-z0-9_-]{20,}`)
	// secretRe es más amplia: lo que se oculta de cualquier texto que salga
	// de la herramienta antes de mostrarlo (un prompt).
	secretRe = regexp.MustCompile(`sk-ant-[A-Za-z0-9_-]{6,}`)
	urlRe    = regexp.MustCompile("https?://[^\\s<>\"'`]+")
	// codeWordRe: "code" o "código" como palabra (no CLAUDE_CODE_OAUTH_TOKEN).
	codeWordRe = regexp.MustCompile(`(^|[^\pL\pN_])(code|código|codigo)($|[^\pL\pN_])`)
)

// Límites de la lectura.
const (
	maxFlowBuf  = 64 << 10 // texto que se conserva
	maxURL      = 4096
	maxPrompt   = 200
	maxCodeAsks = 3 // veces que se pide el código, como mucho
)

// findToken busca el token en s. Si el token llega hasta el final de s y no
// es final, puede que falte un trozo: aún no se da por encontrado.
func findToken(s string, final bool) (string, bool) {
	for _, m := range tokenRe.FindAllStringIndex(s, -1) {
		if m[1] < len(s) || final {
			return s[m[0]:m[1]], true
		}
	}
	return "", false
}

// redactSecrets oculta en s todo lo que tenga forma de token.
func redactSecrets(s string) string {
	return secretRe.ReplaceAllString(s, "[oculto]")
}

// URL que se ofrece abrir, por preferencia.
const (
	urlNone      = iota
	urlOther     // cualquier https
	urlPreferred // de Anthropic o Claude
	urlAuth      // de Anthropic o Claude y con pinta de autorización OAuth
)

// bestURL devuelve la mejor URL https de s y su rango (urlNone si no hay).
// Una URL que llega hasta el final de s, sin final, puede estar a medias y
// no cuenta.
func bestURL(s string, final bool) (string, int) {
	best, rank := "", urlNone
	for _, m := range urlRe.FindAllStringIndex(s, -1) {
		if m[1] == len(s) && !final {
			continue
		}
		raw := strings.TrimRight(s[m[0]:m[1]], ".,;:!?)]}")
		if r := urlRank(raw); r > rank {
			best, rank = raw, r
		}
	}
	return best, rank
}

// urlRank valida u (https, con host, sin usuario, sin nada con forma de
// token) y la clasifica.
func urlRank(u string) int {
	if len(u) > maxURL || secretRe.MatchString(u) {
		return urlNone
	}
	p, err := url.Parse(u)
	if err != nil || p.Scheme != "https" || p.Hostname() == "" || p.User != nil {
		return urlNone
	}
	if !preferredHost(strings.ToLower(p.Hostname())) {
		return urlOther
	}
	if strings.Contains(strings.ToLower(p.Path), "oauth") || p.Query().Has("client_id") {
		return urlAuth
	}
	return urlPreferred
}

func preferredHost(h string) bool {
	for _, d := range []string{"claude.ai", "anthropic.com", "claude.com"} {
		if h == d || strings.HasSuffix(h, "."+d) {
			return true
		}
	}
	return false
}

// findCodePrompt busca en s la última línea que pide pegar un código y la
// devuelve ya preparada para mostrarla (sin secretos, recortada). La última
// línea, sin \n, puede estar a medias: solo cuenta si ya termina como una
// pregunta (">", ":" o "?").
func findCodePrompt(s string) (string, bool) {
	lines := strings.Split(s, "\n")
	for i := len(lines) - 1; i >= 0; i-- {
		if i == len(lines)-1 && !promptEnd(lines[i]) {
			continue
		}
		if isCodePrompt(lines[i]) {
			return text.Trunc(redactSecrets(strings.TrimSpace(lines[i])), maxPrompt), true
		}
	}
	return "", false
}

// isCodePrompt: la línea pide un código ("Paste code here if prompted >",
// "Enter the code:", "Pega el código:"…). Una URL no es una pregunta
// (lleva "code=" en la consulta).
func isCodePrompt(line string) bool {
	l := strings.ToLower(strings.TrimSpace(line))
	if l == "" || len(l) > 300 || strings.Contains(l, "://") {
		return false
	}
	code := codeWordRe.MatchString(l)
	paste := containsAny(l, "paste", "pega")
	ask := paste || containsAny(l, "enter ", "introduce", "escribe", "ingresa", "type ")
	return code && (ask || promptEnd(l)) || paste && promptEnd(l)
}

// promptEnd: la línea termina como una pregunta.
func promptEnd(line string) bool {
	l := strings.TrimSpace(line)
	return strings.HasSuffix(l, ">") || strings.HasSuffix(l, ":") || strings.HasSuffix(l, "?")
}

// codeRejected: tras pegar el código, la herramienta dice que no sirvió.
func codeRejected(s string) bool {
	return containsAny(strings.ToLower(s), "invalid", "error", "expired", "try again", "failed",
		"inválido", "incorrecto", "caducado", "inténtalo")
}

func containsAny(s string, subs ...string) bool {
	for _, sub := range subs {
		if strings.Contains(s, sub) {
			return true
		}
	}
	return false
}

// flowAction es lo que hay que hacer tras leer un trozo de salida.
type flowAction struct {
	token   string // token encontrado: se termina
	openURL string // URL que abrir ("" = ninguna nueva)
	ask     string // pregunta para pedir el código ("" = ninguna)
}

// tokenFlow sigue la salida de `claude setup-token`: decide cuándo abrir
// una URL, cuándo pedir el código y cuándo apareció el token. No es seguro
// para varias goroutines (lo protege quien lo usa).
type tokenFlow struct {
	buf        string
	urlRank    int  // rango de la última URL ofrecida
	asks       int  // veces que se pidió el código
	waiting    bool // hay una petición del código sin contestar
	answeredAt int  // len(buf) al contestar la última (-1 = nunca)
}

func newTokenFlow() *tokenFlow { return &tokenFlow{answeredAt: -1} }

// feed añade chunk; final = no llegará más salida.
func (f *tokenFlow) feed(chunk string, final bool) flowAction {
	f.append(chunk)
	if tok, ok := findToken(f.buf, final); ok {
		return flowAction{token: tok}
	}
	var a flowAction
	if u, r := bestURL(f.buf, final); r > f.urlRank {
		a.openURL, f.urlRank = u, r
	}
	if p, ok := f.codePrompt(); ok {
		a.ask = p
		f.waiting = true
		f.asks++
	}
	return a
}

// codePrompt: la primera vez, cualquier petición del código; después de
// contestar, solo una que siga a un rechazo.
func (f *tokenFlow) codePrompt() (string, bool) {
	if f.waiting || f.asks >= maxCodeAsks {
		return "", false
	}
	if f.answeredAt < 0 {
		return findCodePrompt(f.buf)
	}
	after := f.buf[f.answeredAt:]
	if !codeRejected(after) {
		return "", false
	}
	return findCodePrompt(after)
}

// answered: la petición del código se contestó (o se dejó vacía).
func (f *tokenFlow) answered() {
	f.waiting = false
	f.answeredAt = len(f.buf)
}

// append guarda chunk con el tope maxFlowBuf (se descarta lo más antiguo).
func (f *tokenFlow) append(chunk string) {
	f.buf += chunk
	if over := len(f.buf) - maxFlowBuf; over > 0 {
		f.buf = f.buf[over:]
		if f.answeredAt >= 0 {
			f.answeredAt = max(0, f.answeredAt-over)
		}
	}
}
