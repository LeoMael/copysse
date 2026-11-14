package claude

import (
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"copysse/internal/domain"
)

// settingsWithoutHooks avisa si se copia settings.json sin hooks/ y los
// ajustes usan hooks: seguirán apuntando a los scripts del origen.
func settingsWithoutHooks(srcDir string, copied map[string]bool) []domain.Warning {
	if !copied["settings"] || copied["hooks"] {
		return nil
	}
	settings, _ := os.ReadFile(filepath.Join(srcDir, "settings.json"))
	_, hooksErr := os.Stat(filepath.Join(srcDir, "hooks"))
	if hooksErr != nil && !strings.Contains(string(settings), `"hooks"`) {
		return nil
	}
	return []domain.Warning{{Code: domain.WarnGeneric, Text: "copias settings.json pero no hooks/: los hooks de la cuenta " +
		"nueva seguirán apuntando a los scripts de " + srcDir + " (si los borras o cambias allí, afecta a las dos cuentas; " +
		"si faltan, el hook no corre). Añade hooks a --copy para llevarlos (p. ej. block-claude-coauthor.sh)"}}
}

// shRef encuentra nombres de scripts .sh en el texto de settings.json.
var shRef = regexp.MustCompile(`[A-Za-z0-9._-]+\.sh\b`)

// shHooksWarning avisa, en Windows nativo, de que los hooks .sh que se copian
// (archivos de hooks/ o comandos de settings.json) solo se ejecutan con Git
// Bash: sin él Claude Code usa PowerShell y el hook no corre.
func shHooksWarning(goos string, getenv func(string) string, srcDir string, copied map[string]bool) []domain.Warning {
	if goos != "windows" {
		return nil
	}
	names := shHookNames(srcDir, copied)
	if len(names) == 0 {
		return nil
	}
	msg := "hooks .sh (" + strings.Join(names, ", ") + "): en Windows nativo Claude Code solo los ejecuta con Git Bash " +
		"(CLAUDE_CODE_GIT_BASH_PATH); sin él usa PowerShell y el hook no corre (un bloqueo como block-claude-coauthor.sh dejaría de bloquear)"
	if getenv("CLAUDE_CODE_GIT_BASH_PATH") == "" {
		msg += ". CLAUDE_CODE_GIT_BASH_PATH no está definida en este entorno"
	}
	return []domain.Warning{{Code: domain.WarnGeneric, Text: msg}}
}

// shHookNames lista, ordenados y sin repetir, los scripts .sh que se copian.
func shHookNames(srcDir string, copied map[string]bool) []string {
	seen := map[string]bool{}
	add := func(n string) { seen[n] = true }
	if copied["hooks"] {
		if root, err := filepath.EvalSymlinks(filepath.Join(srcDir, "hooks")); err == nil {
			_ = filepath.WalkDir(root, func(_ string, d fs.DirEntry, err error) error {
				if err == nil && !d.IsDir() && strings.EqualFold(filepath.Ext(d.Name()), ".sh") {
					add(d.Name())
				}
				return nil
			})
		}
	}
	if copied["settings"] {
		data, _ := os.ReadFile(filepath.Join(srcDir, "settings.json"))
		for _, m := range shRef.FindAllString(string(data), -1) {
			add(m)
		}
	}
	names := make([]string, 0, len(seen))
	for n := range seen {
		names = append(names, n)
	}
	sort.Strings(names)
	return names
}
