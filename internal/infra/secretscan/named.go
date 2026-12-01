package secretscan

import (
	"bytes"
	"regexp"

	"copysse/internal/domain"
)

// named son los detectores que además miran lo que por su nombre suele llevar
// secretos (secretname.Sensitive): de un references/secrets.md o un secrets.sh
// decide el contenido, y en un archivo cualquiera darían demasiados falsos
// positivos.
var named = []detector{
	// password = "x", secret:'x', "api_token" => "x".
	{kind: domain.SecretField, re: regexp.MustCompile(`(?i)(?:pass|pwd|secret|token|api_?key|credential)[a-z0-9_-]*["']?[ \t]*(?::=|=>|=|:)[ \t]*` +
		`["']([^\s"'$\\{}<>\[\]()]{4,})["']`), value: 1},
	// DB_PASS=x, export PASSWORD=x: sin comillas ni espacios, hasta el final de
	// la palabra.
	{kind: domain.SecretAssignment, re: regexp.MustCompile(`(?:^|[\s;])(?:[A-Z0-9]+_)*(?:PASS|PASSWD|PASSWORD|PASSPHRASE|PWD|SECRET|TOKEN)(?:_[A-Z0-9]+)*=` +
		"([^\\s\"'`$\\\\{}<>\\[\\](),;]{4,})(?:$|[\\s;])"), value: 1},
	{kind: domain.SecretField, re: regexp.MustCompile(`(?i)\bbearer[ \t]+([A-Za-z0-9_.+/=-]{16,})`), value: 1},
	// postgres://usuario:contraseña@servidor
	{kind: domain.SecretField, re: regexp.MustCompile(`[a-z][a-z0-9+.-]*://[^\s/:@"'<>]*:([^\s/@"'<>${}\[\]]+)@`), value: 1,
		valid: func(m [][]byte) bool { return !sampleWord.Match(m[1]) }},
}

// sampleWord es la contraseña de una dirección de ejemplo (user:password@host).
var sampleWord = regexp.MustCompile(`(?i)^(?:pass|passwd|password|pwd|secret|contraseña|x+|\*+|\.+)$`)

// namedKinds son los tipos que los detectores named ven en line.
func namedKinds(line []byte, skip bool, found func(kind string)) {
	line = bytes.TrimRight(line, "\r\n")
	for _, d := range named {
		if d.matches(line, skip) {
			found(d.kind)
		}
	}
}
