package secretscan

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"copysse/internal/app"
	"copysse/internal/domain"
)

// Valores de prueba con la forma de secretos reales (ninguno lo es).
var fixtureSecrets = map[string]string{
	domain.SecretAnthropic:  "sk-ant-api03-PRUEBAxNOxESxUNAxLLAVExREALx0123456789",
	domain.SecretOpenAI:     "sk-proj-PRUEBAxNOxESxUNAxLLAVExREALx0123",
	domain.SecretGitHub:     "ghp_PRUEBAxNOxESxUNxTOKENxREALx0123456789",
	domain.SecretAWS:        "AKIAPRUEBANOESREAL12",
	domain.SecretPrivateKey: "-----BEGIN OPENSSH PRIVATE KEY-----",
	domain.SecretSlack:      "xoxb-PRUEBA-no-es-real-0123",
	domain.SecretAssignment: "DEPLOY_TOKEN=valorDePruebaNoReal99",
	domain.SecretGoogle:     "AIzaPRUEBAxNOxESxUNAxCLAVExREALx0123456",
	domain.SecretNPM:        "npm_PRUEBAxNOxESxUNxTOKENxREALx0123456789",
	domain.SecretGitLab:     "glpat-PRUEBAxNOxESxREAL0123",
	domain.SecretDotEnv:     `{"type":"tool_use","name":"Read","input":{"file_path":"/home/ana/web/.env"}}`,
}

// fixture es una conversación .jsonl con un secreto de cada tipo (el de
// Anthropic dos veces), un .env de ejemplo y ruido que no debe contar.
func fixture(t *testing.T) (dir string, secrets []string) {
	t.Helper()
	dir = t.TempDir()
	var lines []string
	for kind, v := range fixtureSecrets {
		b, _ := json.Marshal(map[string]any{"type": "user", "message": map[string]string{"content": "dato " + v}})
		if kind == domain.SecretDotEnv {
			b = []byte(v)
		}
		lines = append(lines, string(b))
		secrets = append(secrets, v)
	}
	lines = append(lines, `{"message":"otra vez sk-ant-api03-PRUEBAxNOxESxUNAxLLAVExREALx0123456789"}`,
		`{"message":"plantilla en .env.example y API_KEY=$API_KEY y una palabra skeptical sk-corta"}`,
		`{"message":"`+strings.Repeat("x", 3<<20)+` ghp_PRUEBAxLINEAxLARGAxNOxESxREALx0123456789"}`)
	must(t, os.WriteFile(filepath.Join(dir, "chat.jsonl"), []byte(strings.Join(lines, "\n")+"\n"), 0o600))
	must(t, os.MkdirAll(filepath.Join(dir, "sub"), 0o700))
	must(t, os.WriteFile(filepath.Join(dir, "sub", "otro.txt"), []byte("AWS: ASIAPRUEBANOESREAL23\n"), 0o600))
	must(t, os.Symlink("/etc/passwd", filepath.Join(dir, "enlace")))
	return dir, secrets
}

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

// TestScanFindsWithoutValues: los detectores encuentran los secretos de la
// fixture (por tipo y línea) sin devolver nunca su valor.
func TestScanFindsWithoutValues(t *testing.T) {
	dir, secrets := fixture(t)
	got, err := Scanner{}.ScanSecrets(context.Background(), []app.ExportEntry{{Src: dir},
		{Data: []byte("SLACK_BOT_TOKEN=xoxp-PRUEBA-no-es-real-9876\n")}})
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]int{domain.SecretAnthropic: 2, domain.SecretOpenAI: 1, domain.SecretGitHub: 2, domain.SecretAWS: 2,
		domain.SecretPrivateKey: 1, domain.SecretSlack: 2, domain.SecretAssignment: 2, domain.SecretDotEnv: 1, domain.SecretGoogle: 1, domain.SecretNPM: 1,
		domain.SecretGitLab: 1}
	counts := map[string]int{}
	for _, c := range got {
		counts[c.Kind] = c.Count
	}
	for k, n := range want {
		if counts[k] != n {
			t.Errorf("%s: %d líneas, se esperaban %d (todo: %v)", k, counts[k], n, got)
		}
	}
	if len(counts) != len(want) {
		t.Errorf("tipos de más: %v", got)
	}
	out := fmt.Sprintf("%+v %#v", got, got)
	for _, s := range secrets {
		if strings.Contains(out, s) {
			t.Fatalf("el resultado lleva un valor: %s", out)
		}
	}
}

func TestScanCanceledAndMissing(t *testing.T) {
	dir, _ := fixture(t)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := (Scanner{}).ScanSecrets(ctx, []app.ExportEntry{{Src: dir}}); err == nil {
		t.Fatal("cancelado: se esperaba error")
	}
	got, err := Scanner{}.ScanSecrets(context.Background(), []app.ExportEntry{{Src: filepath.Join(dir, "no-existe")}})
	if err != nil || len(got) != 0 {
		t.Fatalf("lo que no existe no cuenta: %v %v", got, err)
	}
}

// TestRedact: el título o el primer mensaje se enseñan sin el valor de
// ningún posible secreto (y una llave privada, sin su cuerpo).
func TestRedact(t *testing.T) {
	in := "usa sk-ant-api03-PRUEBAxNOxESxUNAxLLAVExREALx0123456789 y sk-proj-PRUEBAxNOxESxUNAxLLAVExREALx0123, " +
		"AKIAPRUEBANOESREAL12, DEPLOY_TOKEN=valorDePruebaNoReal99, xoxb-PRUEBA-no-es-real-0123 " +
		"-----BEGIN OPENSSH PRIVATE KEY-----\\nCUERPOxDExLAxLLAVE\\n-----END OPENSSH PRIVATE KEY----- y lee .env"
	out := Redact(in)
	for _, s := range []string{"PRUEBA", "valorDe", "CUERPO"} {
		if strings.Contains(out, s) {
			t.Fatalf("queda %q: %s", s, out)
		}
	}
	if !strings.HasPrefix(out, "usa [posible secreto] y [posible secreto]") || !strings.HasSuffix(out, "y lee .env") {
		t.Fatal(out)
	}
	if Redact("hola, nada que tapar") != "hola, nada que tapar" {
		t.Fatal("cambió un texto sin secretos")
	}
}

// TestRedactAfterTrunc es la prueba de concepto de la auditoría (B2),
// invertida: un token partido por el corte del primer mensaje (200 runas)
// ya no casa con su expresión, pero tampoco se ve ningún trozo suyo.
func TestRedactAfterTrunc(t *testing.T) {
	tok := "ghp_" + "Ab1Cd2Ef3Gh4Ij5Kl6Mn7Op8Qr9St0Uv1Wx2"
	prompt := strings.Repeat("x", 200-4-29) + " " + tok + " resto"
	cut := []rune(strings.Join(strings.Fields(prompt), " "))[:200]
	out := Redact(string(cut))
	if strings.Contains(out, "ghp_") || strings.Contains(out, tok[4:12]) {
		t.Fatalf("se ve parte del token: …%s", out[len(out)-40:])
	}
	if !strings.HasSuffix(out, hidden) {
		t.Fatalf("no se tapó el final: …%s", out[len(out)-40:])
	}
	if got := Redact("export API_TOKEN=abc"); strings.Contains(got, "abc") {
		t.Fatalf("asignación cortada sin tapar: %q", got)
	}
	if got := Redact("usa el .env de ejemplo"); got != "usa el .env de ejemplo" {
		t.Fatalf("tapó algo que no es un valor: %q", got)
	}
}

// Tapar dos veces (el detector y la vista previa) deja el texto igual.
func TestRedactIdempotent(t *testing.T) {
	once := Redact("lee el .env: ANTHROPIC_API_KEY=sk-ant-api03-PRUEBAxNOxESxREALx0123456789")
	if twice := Redact(once); twice != once || strings.Count(once, hidden) != 1 {
		t.Fatalf("una vez %q, dos %q", once, twice)
	}
}

// Lo de un JSON o un YAML con un valor escrito, y nada más.
func TestSecretField(t *testing.T) {
	for in, want := range map[string]bool{`{"password": "valorDePrueba"}`: true, `api_key: 'valorDePrueba'`: true, `"accessToken":"valorDePrueba"`: true,
		`//r/:_authToken=valorDePrueba`: true, `password: ${PASS}`: false, `{"password": "$PASSWORD"}`: false, `{"input_tokens": 12}`: false,
		`"password": ""`: false, `la password: cámbiala`: false} {
		got, err := Scanner{}.ScanSecrets(context.Background(), []app.ExportEntry{{Data: []byte(in)}})
		if err != nil || (len(got) > 0) != want {
			t.Errorf("%s: %v %v", in, got, err)
		}
		if want && strings.Contains(Redact(in), "valorDePrueba") {
			t.Errorf("%s: sin tapar: %s", in, Redact(in))
		}
	}
}
