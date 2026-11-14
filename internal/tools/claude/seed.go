package claude

import (
	"os"
	"path/filepath"

	"copysse/internal/app"
	"copysse/internal/domain"
	"copysse/internal/fsplan"
)

// Marca de bienvenida (EXPERIMENTAL, ARQUITECTURA.md §6.8): una carpeta de
// cuenta nueva sin .claude.json hace que Claude Code muestre la bienvenida
// (tema, inicio de sesión…) aunque la cuenta ya tenga llave, y con la
// llave por entorno vuelve a pedir que se inicie sesión. Con
// `{"hasCompletedOnboarding":true}` arranca directamente. El campo no está
// documentado: si Claude deja de usarlo, solo vuelve la bienvenida. Nunca
// se pisa un .claude.json que ya exista (fsplan.KeepExisting).

// onboardingSeed es el contenido inicial de .claude.json.
const onboardingSeed = "{\"hasCompletedOnboarding\":true}\n"

var _ app.AccountSeeder = (*Tool)(nil)

// SeedAccount crea <carpeta>/.claude.json con la bienvenida marcada como
// vista, si no existe.
//
// La principal solo en Windows (tras instalarle una llave): su .claude.json
// es ~/.claude.json, salvo que CLAUDE_CONFIG_DIR apunte a su carpeta. En
// Unix las funciones de shell bastan y no se toca su configuración.
func (t *Tool) SeedAccount(acc domain.Account) ([]fsplan.Op, []string) {
	dst := t.seedPath(acc)
	if dst == "" {
		return nil, nil
	}
	put := fsplan.Put{Dst: dst, Data: []byte(onboardingSeed), Perm: 0o600, Policy: fsplan.KeepExisting}
	return []fsplan.Op{put}, []string{".claude.json con la bienvenida ya vista (EXPERIMENTAL: Claude arranca sin " +
		"pedir el tema ni el inicio de sesión de bienvenida)"}
}

// seedPath es el .claude.json de acc ("" = no se siembra).
func (t *Tool) seedPath(acc domain.Account) string {
	if !acc.IsMain() {
		if acc.Home == "" || !filepath.IsAbs(acc.Home) {
			return ""
		}
		return filepath.Join(acc.Home, ".claude.json")
	}
	if t.system() != "windows" {
		return ""
	}
	if dir := configDirFor(acc); dir != "" {
		return filepath.Join(dir, ".claude.json")
	}
	home, err := t.userHome()
	if err != nil || !filepath.IsAbs(home) {
		return ""
	}
	return filepath.Join(home, ".claude.json")
}

// userHome es la carpeta personal (las pruebas la cambian).
func (t *Tool) userHome() (string, error) {
	if t.homeDir != nil {
		return t.homeDir()
	}
	return os.UserHomeDir()
}
