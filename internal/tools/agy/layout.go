package agy

import (
	"os"
	"path/filepath"

	"copysse/internal/app"
	"copysse/internal/domain"
	"copysse/internal/fsplan"
)

// GeminiDirEnv describes the account root. The CLI also needs --gemini_dir:
// version 1.5.16 does not use this environment variable for every subcommand.
const GeminiDirEnv = "ANTIGRAVITY_GEMINI_DIR"
const ForceFileEnv = "AGY_CLI_FORCE_FILE_TOKEN_STORAGE"

type layout struct{}

func (layout) EnvVar() string { return GeminiDirEnv }
func (layout) MainHome() (string, error) {
	h, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(h, ".gemini"), nil
}

// SeedAccount selects personal Google OAuth only for a newly created profile.
func (t *Tool) SeedAccount(acc domain.Account) ([]fsplan.Op, []string) {
	if acc.IsMain() || !filepath.IsAbs(acc.Home) {
		return nil, nil
	}
	return []fsplan.Op{fsplan.Put{Dst: filepath.Join(acc.Home, "antigravity-cli", "settings.json"), Data: []byte("{\"auth\":{\"type\":\"oauth-personal\"}}\n"), Perm: 0o600, Policy: fsplan.KeepExisting}}, []string{"Inicio de sesión de Google independiente (agy 1.5.16 o posterior)"}
}
func (l layout) Home(name string) (string, error) {
	if name == "" || name == domain.DefaultAccount {
		if h := os.Getenv(GeminiDirEnv); h != "" {
			return filepath.Clean(h), nil
		}
		return l.MainHome()
	}
	if err := domain.ValidAccountName(name); err != nil {
		return "", err
	}
	h, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(h, ".gemini-copysse-"+name), nil
}

// AccountLaunch keeps native agy unchanged for the main account. Extra
// accounts always use their own data and file credentials, never the shared
// OS keyring. Requires agy >= 1.5.16.
func (t *Tool) AccountLaunch(acc domain.Account) app.LaunchConfig {
	if acc.IsMain() {
		return app.LaunchConfig{}
	}
	return app.LaunchConfig{
		Args:  []string{"--gemini_dir=" + acc.Home},
		Env:   []string{ForceFileEnv + "=1", "AGY_CLI_DISABLE_AUTO_UPDATE=true"},
		Unset: []string{"AGY_ADC_AUTH", "GOOGLE_APPLICATION_CREDENTIALS", "GEMINI_API_KEY", "GOOGLE_API_KEY", "ANTIGRAVITY_CREDENTIAL_SCOPE", "AGY_CLI_CDE_AUTH_ACTION", "AGY_CDE_SEAMLESS_AUTH", "AGY_CDE_ENTERPRISE_AUTH"},
	}
}
