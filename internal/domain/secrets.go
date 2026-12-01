package domain

// SecretCount es cuántas líneas de una conversación casan con un detector de
// posibles secretos (docs/SERVIDOR.md §4.3). Nunca lleva el valor ni el
// texto de la línea: solo el tipo y el recuento.
type SecretCount struct {
	Kind  string
	Count int
}

// Tipos de posible secreto.
const (
	SecretAnthropic  = "anthropic_key"  // sk-ant-…
	SecretOpenAI     = "openai_key"     // sk-…
	SecretGitHub     = "github_token"   // ghp_…, github_pat_…
	SecretAWS        = "aws_key"        // AKIA…
	SecretPrivateKey = "private_key"    // -----BEGIN … PRIVATE KEY-----
	SecretSlack      = "slack_token"    // xoxb-…, xoxp-…
	SecretAssignment = "env_assignment" // ALGO_TOKEN=…, ALGO_KEY=…
	SecretDotEnv     = "dotenv_read"    // lecturas de un .env
	SecretGoogle     = "google_key"     // AIza…, ya29.…
	SecretNPM        = "npm_token"      // npm_…, _authToken=
	SecretGitLab     = "gitlab_token"   // glpat-…
	SecretField      = "secret_field"   // "password": "…" en un JSON o un YAML
)

// SecretTotal es la suma de los recuentos.
func SecretTotal(cs []SecretCount) int {
	n := 0
	for _, c := range cs {
		n += c.Count
	}
	return n
}
