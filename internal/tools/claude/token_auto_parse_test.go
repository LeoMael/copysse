package claude

import (
	"strings"
	"testing"

	"copysse/internal/infra/text"
)

// Salidas de ejemplo de `claude setup-token`, SINTÉTICAS (no se puede
// ejecutar el real en las pruebas: crearía un token de verdad). Imitan lo
// que dibuja una interfaz Ink: colores, cursor oculto, borrado de líneas,
// hipervínculos OSC 8 y \r\n.
const (
	fakeTok  = "sk-ant-oat01-AbCdEfGhIjKlMnOpQrStUvWxYz0123456789_-AbCdEfGhIjKlMnOpQrStUvWxYz0123456789_-xyzXYZ"
	authURL  = "https://claude.ai/oauth/authorize?code=true&client_id=9d1c250a&response_type=code&redirect_uri=https%3A%2F%2Fconsole.anthropic.com%2Foauth%2Fcode%2Fcallback&scope=user%3Ainference&state=Zm9v"
	rawStart = "\x1b[?25l\x1b[2K\x1b[1G\x1b[38;5;174m✻\x1b[39m Welcome to \x1b[1mClaude Code\x1b[22m\r\n" +
		"\x1b[2K\x1b[1GOpening browser to sign in…\r\n" +
		"\x1b[2K\x1b[1GBrowser didn't open? Use the url below to sign in:\r\n\r\n" +
		"\x1b]8;;" + authURL + "\x1b\\\x1b[2m" + authURL + "\x1b[22m\x1b]8;;\x1b\\\r\n\r\n" +
		"\x1b[2K\x1b[1GPaste code here if prompted \x1b[1C> \x1b[7m \x1b[27m"
	rawEcho  = "\x1b[2K\x1b[1GPaste code here if prompted > CODIGO-SECRETO\x1b[7m \x1b[27m"
	rawToken = "\r\n\x1b[2K\x1b[1G\x1b[32m✓ Long-lived authentication token created successfully!\x1b[39m\r\n\r\n" +
		"Your OAuth token (valid for 1 year):\r\n\r\n\x1b[1m" + fakeTok + "\x1b[22m\r\n\r\n" +
		"Store this token securely. You won't be able to see it again.\r\n\r\n" +
		"Use this token by setting: export CLAUDE_CODE_OAUTH_TOKEN=<token>\r\n\x1b[?25h"
	rawReject = "\r\n\x1b[31mOAuth error: Invalid code. Please make sure the full code was copied.\x1b[39m\r\n" +
		"Paste code here if prompted > "
)

func clean(s string) string {
	var c text.TermCleaner
	return c.Clean([]byte(s))
}

func TestFindToken(t *testing.T) {
	tests := []struct {
		name  string
		in    string
		final bool
		want  string
	}{
		{"con salto", "token:\n" + fakeTok + "\nok", false, fakeTok},
		{"al final, sin cerrar", "token: " + fakeTok, false, ""},
		{"al final, salida terminada", "token: " + fakeTok, true, fakeTok},
		{"corto", "sk-ant-oat01-abc\n", false, ""},
		{"sin dígitos de versión", "sk-ant-oatXX-" + strings.Repeat("a", 30) + "\n", false, ""},
		{"de la pantalla de Claude", clean(rawStart + rawToken), false, fakeTok},
		{"marcador <token>", "export CLAUDE_CODE_OAUTH_TOKEN=<token>\n", true, ""},
		{"api key no", "sk-ant-api03-" + strings.Repeat("a", 40) + "\n", true, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := findToken(tt.in, tt.final)
			if got != tt.want || ok != (tt.want != "") {
				t.Errorf("findToken = %q, %v; quiero %q", got, ok, tt.want)
			}
		})
	}
}

func TestBestURL(t *testing.T) {
	tests := []struct {
		name  string
		in    string
		final bool
		want  string
		rank  int
	}{
		{"oauth de claude.ai", clean(rawStart), false, authURL, urlAuth},
		{"prefiere la de autorización", "docs https://docs.anthropic.com/x and " + authURL + " .", false, authURL, urlAuth},
		{"otra https", "ve a https://example.org/login.\n", false, "https://example.org/login", urlOther},
		{"subdominio", "https://console.anthropic.com/settings\n", false, "https://console.anthropic.com/settings", urlPreferred},
		{"claude.com", "https://platform.claude.com/oauth/authorize?x=1\n", false, "https://platform.claude.com/oauth/authorize?x=1", urlAuth},
		{"http no", "http://claude.ai/oauth/authorize\n", true, "", urlNone},
		{"localhost http no", "callback http://localhost:54545/callback\n", true, "", urlNone},
		{"con usuario no", "https://user:pw@claude.ai/oauth\n", true, "", urlNone},
		{"host falso", "https://claude.ai.evil.example/oauth\n", false, "https://claude.ai.evil.example/oauth", urlOther},
		{"a medias", "url: https://claude.ai/oauth/auth", false, "", urlNone},
		{"a medias, final", "url: https://claude.ai/oauth/auth", true, "https://claude.ai/oauth/auth", urlAuth},
		{"con token no", "https://claude.ai/x?t=" + fakeTok + "\n", true, "", urlNone},
		{"entre paréntesis", "(https://claude.ai/login)\n", false, "https://claude.ai/login", urlPreferred},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, rank := bestURL(tt.in, tt.final)
			if got != tt.want || rank != tt.rank {
				t.Errorf("bestURL = %q (%d); quiero %q (%d)", got, rank, tt.want, tt.rank)
			}
		})
	}
}

func TestIsCodePrompt(t *testing.T) {
	yes := []string{
		"Paste code here if prompted >",
		"Paste code here if prompted > ",
		"Enter the authorization code:",
		"Pega aquí el código:",
		"Código de autorización:",
		"Paste here >",
		"? Paste the code from your browser",
	}
	no := []string{
		"",
		"Opening browser to sign in…",
		"Browser didn't open? Use the url below to sign in:",
		authURL,
		"Use this token by setting: export CLAUDE_CODE_OAUTH_TOKEN=<token>",
		"✓ Long-lived authentication token created successfully!",
		"Your OAuth token (valid for 1 year):",
		"Store this token securely. You won't be able to see it again.",
		"Claude Code source code",
	}
	for _, l := range yes {
		if !isCodePrompt(l) {
			t.Errorf("isCodePrompt(%q) = false", l)
		}
	}
	for _, l := range no {
		if isCodePrompt(l) {
			t.Errorf("isCodePrompt(%q) = true", l)
		}
	}
}

func TestFindCodePromptRedacts(t *testing.T) {
	p, ok := findCodePrompt("x\nPaste code (" + fakeTok + ") here >\n")
	if !ok || strings.Contains(p, "sk-ant-oat") || !strings.Contains(p, "[oculto]") {
		t.Errorf("findCodePrompt = %q, %v", p, ok)
	}
	if got := redactSecrets("a " + fakeTok + " b sk-ant-api03-zzzzzzzz"); strings.Contains(got, "sk-ant-") {
		t.Errorf("redactSecrets = %q", got)
	}
}

// feedAll alimenta el flujo con raw limpio en trozos de n bytes (como
// llegaría de la pseudoterminal) y junta las acciones.
func feedAll(f *tokenFlow, raw string, n int) []flowAction {
	var c text.TermCleaner
	var out []flowAction
	for i := 0; i < len(raw); i += n {
		a := f.feed(c.Clean([]byte(raw[i:min(i+n, len(raw))])), false)
		if a != (flowAction{}) {
			out = append(out, a)
		}
	}
	return out
}

// TestTokenFlow: con cualquier troceado, una URL, una pregunta, y el token
// tras contestar; la pregunta no se repite por el eco del código.
func TestTokenFlow(t *testing.T) {
	for _, n := range []int{1, 3, 7, 64, 4096} {
		f := newTokenFlow()
		acts := feedAll(f, rawStart, n)
		var urls, asks []string
		for _, a := range acts {
			if a.token != "" {
				t.Fatalf("trozo %d: token antes de tiempo", n)
			}
			if a.openURL != "" {
				urls = append(urls, a.openURL)
			}
			if a.ask != "" {
				asks = append(asks, a.ask)
			}
		}
		if len(urls) != 1 || urls[0] != authURL {
			t.Errorf("trozo %d: urls = %q", n, urls)
		}
		if len(asks) != 1 || !strings.HasPrefix(asks[0], "Paste code here if prompted") {
			t.Errorf("trozo %d: preguntas = %q", n, asks)
		}
		f.answered()
		acts = feedAll(f, rawEcho+rawToken, n)
		if len(acts) == 0 || acts[len(acts)-1].token != fakeTok {
			t.Fatalf("trozo %d: acciones finales = %+v", n, acts)
		}
		for _, a := range acts[:len(acts)-1] {
			if a.ask != "" || a.openURL != "" {
				t.Errorf("trozo %d: acción de más %+v", n, a)
			}
		}
	}
}

// TestTokenFlowReject: si Claude rechaza el código, se vuelve a pedir,
// como mucho maxCodeAsks veces.
func TestTokenFlowReject(t *testing.T) {
	f := newTokenFlow()
	feedAll(f, rawStart, 4096)
	for i := 1; i < maxCodeAsks; i++ {
		f.answered()
		acts := feedAll(f, rawEcho+rawReject, 4096)
		if len(acts) != 1 || acts[0].ask == "" {
			t.Fatalf("intento %d: acciones = %+v", i, acts)
		}
	}
	f.answered()
	if acts := feedAll(f, rawEcho+rawReject, 4096); len(acts) != 0 {
		t.Errorf("pregunta de más: %+v", acts)
	}
}

func TestTokenFlowFinalAndCap(t *testing.T) {
	f := newTokenFlow()
	if a := f.feed("token "+fakeTok, false); a.token != "" {
		t.Fatal("token a medias aceptado")
	}
	if a := f.feed("", true); a.token != fakeTok {
		t.Fatalf("final: %+v", a)
	}
	g := newTokenFlow()
	g.answered()
	g.feed(strings.Repeat("x", maxFlowBuf*2), false)
	if len(g.buf) > maxFlowBuf || g.answeredAt != 0 {
		t.Errorf("tope: len=%d answeredAt=%d", len(g.buf), g.answeredAt)
	}
}
