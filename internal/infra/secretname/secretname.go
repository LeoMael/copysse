// Package secretname dice, por su nombre, qué archivos suelen llevar secretos.
// Es la única lista: la usan los traspasos y las subidas de un proyecto
// (infra/gitsnap), las extensiones que se suben o se guardan (app) y el
// buscador de secretos (infra/secretscan). No lee nada.
package secretname

import (
	"path"
	"slices"
	"strings"
)

// Archivos que suelen llevar secretos (docs/SERVIDOR.md §17, decisión 3;
// ampliada con las auditorías B3 y R2-3 de la fase 3), por su nombre en
// minúsculas y sin las colas de una copia (copyTails). Ser amplio no cuesta:
// credentials.go o secrets.py también cuentan.
var (
	names = []string{".env", ".envrc", ".npmrc", ".pypirc", ".netrc", "_netrc", ".git-credentials", ".pgpass",
		".htpasswd", "kubeconfig", ".vault-token", ".terraformrc", ".s3cfg"}
	prefixes = []string{".env.", ".env-", ".env_", "id_rsa", "id_ed25519", "id_ecdsa", "id_dsa",
		"credentials", "secrets", "secret.", "service-account", "service_account", "client_secret",
		"application_default_credentials"}
	suffixes = []string{".env", ".pem", ".key", ".p12", ".pfx", ".ppk", ".p8", ".jks", ".keystore", ".kdbx",
		".tfstate", ".tfvars", ".tfvars.json"}
	// paths van por el final de la ruta entera.
	paths = []string{".docker/config.json", ".kube/config"}
	// copyTails son las colas de una copia o de un descifrado
	// (credentials.json.bak, service-account.json~, secrets.yaml.dec).
	copyTails = []string{".bak", ".old", ".orig", "~", ".dec", ".backup"}
	// examples son las colas de una plantilla de .env, que no lleva secretos.
	examples = []string{".example", ".sample", ".template", ".dist", ".defaults"}
)

// Sensitive dice si el nombre (con su ruta) de un archivo suele llevar secretos.
func Sensitive(name string) bool {
	full := stripCopyTails("/" + strings.ToLower(name))
	n := path.Base(full)
	return slices.Contains(names, n) || hasAny(n, prefixes, strings.HasPrefix) || hasAny(n, suffixes, strings.HasSuffix) ||
		hasAny(full, paths, func(s, p string) bool { return strings.HasSuffix(s, "/"+p) })
}

// docExts son las extensiones de la documentación y del código: su nombre dice
// de qué tratan, no que lleven un secreto.
var docExts = []string{".md", ".mdx", ".mdc", ".markdown", ".rst", ".adoc", ".html", ".py", ".js", ".mjs", ".cjs", ".ts", ".tsx", ".jsx",
	".go", ".rs", ".rb", ".java", ".kt", ".swift", ".c", ".h", ".cc", ".cpp", ".hpp", ".cs", ".php", ".pl", ".lua", ".r", ".sh", ".bash",
	".zsh", ".fish", ".ps1", ".bat", ".cmd"}

// alwaysData son los nombres que no son documentación ni código aunque lleven
// su extensión (.env.sh, id_rsa.py).
var alwaysData = []string{".env", "id_rsa", "id_ed25519", "id_ecdsa", "id_dsa"}

// SensitiveData es Sensitive sin los archivos que son documentación o código
// (references/secrets.md, scripts/credentials.py): de esos decide el contenido.
func SensitiveData(name string) bool {
	base := strings.ToLower(path.Base(name))
	return Sensitive(name) && (!slices.Contains(docExts, path.Ext(base)) || hasAny(base, alwaysData, strings.HasPrefix))
}

// ExampleEnv dice si tail (lo que sigue a «.env») es el de una plantilla.
func ExampleEnv(tail string) bool { return slices.Contains(examples, strings.ToLower(tail)) }

// Example dice si el archivo es una plantilla de .env (.env.example…).
func Example(name string) bool {
	tail, ok := strings.CutPrefix(strings.ToLower(path.Base(name)), ".env")
	return ok && ExampleEnv(tail)
}

// stripCopyTails quita del final de p todas las colas de copia que haya
// («a.key.bak~» es «a.key»), sin dejar vacío el nombre.
func stripCopyTails(p string) string {
	for {
		before := p
		for _, tail := range copyTails {
			if strings.HasSuffix(p, tail) && len(path.Base(p)) > len(tail) {
				p = strings.TrimSuffix(p, tail)
			}
		}
		if p == before {
			return p
		}
	}
}

func hasAny(s string, list []string, match func(s, x string) bool) bool {
	return slices.ContainsFunc(list, func(x string) bool { return match(s, x) })
}
