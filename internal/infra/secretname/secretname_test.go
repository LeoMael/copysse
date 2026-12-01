package secretname

import "testing"

func TestSensitive(t *testing.T) {
	for _, n := range []string{".env", "prod.env", "a/.ENV.local", ".env-prod", ".envrc", ".npmrc", "x/.netrc", "credentials.json",
		"Credentials", "id_rsa", "a.pem", "secrets.yaml.bak~", "x/.docker/config.json", "service-account.json"} {
		if !Sensitive(n) {
			t.Errorf("%s: suele llevar secretos", n)
		}
	}
	for _, n := range []string{"SKILL.md", "environment.md", "key.md", "docker/config.json", "a/credential.md"} {
		if Sensitive(n) {
			t.Errorf("%s: no", n)
		}
	}
	for n, want := range map[string]bool{".env.example": true, "a/.env.Sample": true, ".env": false, ".env.local": false, "x.env.example": false} {
		if Example(n) != want {
			t.Errorf("Example(%s) = %v", n, !want)
		}
	}
}

func TestSensitiveData(t *testing.T) {
	for n, want := range map[string]bool{"references/secrets.md": false, "credentials-and-failure-modes.md": false, "scripts/credentials.py": false,
		"docs/Service-Accounts.MD": false, "secrets.sh": false, ".env": true, "prod.env": true, "credentials.json": true, "credentials": true,
		"secrets.yaml": true, "credentials.txt": true, "a.pem": true, "id_rsa": true, ".netrc": true, "credentials.py.bak": true, "a.md": false,
		".env.sh": true, "a/.ENV.js": true, "id_rsa.py": true, "id_ed25519.md": true, ".env.md": true, "environment.sh": false} {
		if got := SensitiveData(n); got != want {
			t.Errorf("SensitiveData(%s) = %v", n, got)
		}
	}
}
