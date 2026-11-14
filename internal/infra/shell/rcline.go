package shell

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"strings"

	"copysse/internal/infra/text"
)

// SourceLine es la línea que se añade al archivo de arranque rc.
func SourceLine(rc string) (string, error) {
	sh := ShellForRC(rc)
	p, err := ShellFile(sh)
	if err != nil {
		return "", err
	}
	if sh == PowerShell {
		return sourceLinePS(p), nil
	}
	q := text.QuoteShAlways(p)
	return fmt.Sprintf("[ -r %s ] && . %s  %s", q, q, Marker), nil
}

// sourceLinePS es la línea de $PROFILE. Se comprueba que el archivo exista
// porque el perfil puede estar en OneDrive y sincronizarse con equipos donde
// copysse no generó shell.ps1 (sin la comprobación, PowerShell mostraría un
// error en cada arranque).
func sourceLinePS(p string) string {
	q := text.QuotePS(p)
	return fmt.Sprintf("if (Test-Path -LiteralPath %s) { . %s }  %s", q, q, Marker)
}

// RCStatus indica si rc ya tiene una línea de copysse (present) y si es la
// actual (current). Un rc que no existe no tiene ninguna.
func RCStatus(rc string) (present, current bool, err error) {
	want, err := SourceLine(rc)
	if err != nil {
		return false, false, err
	}
	b, err := os.ReadFile(rc)
	if errors.Is(err, fs.ErrNotExist) {
		return false, false, nil
	}
	if err != nil {
		return false, false, err
	}
	b = bytes.TrimPrefix(b, []byte(utf8BOM))
	for _, l := range strings.Split(string(b), "\n") {
		if strings.Contains(l, Marker) {
			present = true
			if strings.TrimSpace(l) == want {
				current = true
			}
		}
	}
	return present, current, nil
}

// InstalledHint son las líneas que conviene mostrar tras instalar en rc.
func InstalledHint(rc string) []string {
	sh := ShellForRC(rc)
	q := text.QuoteShAlways(rc)
	if sh == PowerShell {
		q = text.QuotePS(rc)
	}
	lines := []string{"Listo. Abre una terminal nueva o ejecuta: . " + q}
	if sh == PowerShell {
		lines = append(lines,
			"Si PowerShell dice que la ejecución de scripts está deshabilitada, permite los scripts locales con:",
			"  Set-ExecutionPolicy -Scope CurrentUser RemoteSigned")
	}
	return lines
}
