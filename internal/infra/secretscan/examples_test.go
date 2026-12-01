package secretscan

import (
	"context"
	"testing"

	"copysse/internal/app"
)

func count(t *testing.T, s Scanner, text string) int {
	t.Helper()
	got, err := s.ScanSecrets(context.Background(), []app.ExportEntry{{Dst: "a.md", Data: []byte(text)}})
	if err != nil {
		t.Fatal(err)
	}
	n := 0
	for _, c := range got {
		n += c.Count
	}
	return n
}

// N3: un ejemplo evidente no cuenta si se pide; uno con algo más, sí. Sin
// pedirlo (lo demás de copysse), cuentan todos.
func TestSkipExamples(t *testing.T) {
	for _, ex := range []string{"export OPENAI_API_KEY=your_api_key_here", `API_KEY="tu-clave-aqui"`, `password: "changeme123"`,
		`GITHUB_TOKEN=xxxxxxxxxxxxxxxx`, "`DEPLOY_TOKEN=your-token`", `"apiKey": "YOUR_API_KEY"`, `export AWS_SECRET=replace-with-yours`,
		"key: AKIAIOSFODNN7EXAMPLE", "ghp_xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx", "sk-ant-api03-your-key-goes-right-here", "sk-xxxxxxxxxxxxxxxxxxxxxxxx",
		"DB_PASSWORD=example-password", "STRIPE_KEY=your_stripe_secret_key", "sk-proj-xxxxxxxxxxxxxxxxxxxx1234", "A_TOKEN=YourAccessToken",
		"xoxb-your-token-here"} {
		if n := count(t, Scanner{SkipExamples: true}, ex); n != 0 {
			t.Errorf("%s: cuenta %d", ex, n)
		}
		if count(t, Scanner{}, ex) == 0 {
			t.Errorf("%s: sin pedirlo tiene que contar", ex)
		}
	}
	for _, real := range []string{"DEPLOY_TOKEN=valorDePruebaNoReal99", "A_KEY=your_key_here,B_TOKEN=s3cr3tValor", "A_TOKEN=your_Xk29dk3Ls9a", `password: "hunter22222"`,
		`API_KEY="tu-clave-aqui" DEPLOY_TOKEN=valorDePruebaNoReal99`, "sk-ant-api03-PRUEBAxNOxESxUNAxLLAVExREALx0123456789",
		// F3: el relleno tiene que ser la mayor parte, y todo junto, corto.
		"API_TOKEN=example-kjhgfdsapoiuytrewq", "A_KEY=kjhgfdsapoiuytrewqlkj-here", "A_TOKEN=your-kjhgfdsapoi-mnbvcxzlkjh", "A_TOKEN=your-api-key-token-secret-kjhgfdsapoiuytre", "ghp_xxxxxxxxA1b2C3d4E5f6G7h8I9j0K1l2M3n4",
		"sk-ant-api03-Ab1Cd2Ef3-your-Gh4Ij5Kl6Mn7Op8", "sk-proj-Ab1Cd2Ef3Gh4Ij5Kl6EXAMPLE-Mn7Op8", "AKIAPRUEBANOESREAL12",
		"A_TOKEN=your-key-your-key-your-key-your-key-your-key-your-key-your-key", "password: 'correctohorsebattery'", "ghp_PRUEBAxNOxESxUNxTOKENxREALx0123456789"} {
		if count(t, Scanner{SkipExamples: true}, real) == 0 {
			t.Errorf("%s: no cuenta", real)
		}
	}
	for kind, v := range fixtureSecrets {
		if count(t, Scanner{SkipExamples: true}, v) == 0 {
			t.Errorf("%s: no cuenta", kind)
		}
	}
}
