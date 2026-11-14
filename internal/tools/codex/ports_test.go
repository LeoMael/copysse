package codex

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"copysse/internal/domain"
)

func TestCodexPorts(t *testing.T) {
	base := env(t)
	tool := &Tool{}
	t.Setenv(EnvVar, filepath.Join(base, "otra"))
	home, _ := os.UserHomeDir()
	if m, err := tool.Layout().MainHome(); err != nil || m != filepath.Join(home, ".codex") {
		t.Errorf("MainHome = %q %v", m, err)
	}
	if got := tool.SecretFiles(domain.Account{Home: "/h/.codex-w"}); len(got) != 1 || got[0] != filepath.Join("/h/.codex-w", AuthFile) {
		t.Errorf("SecretFiles = %v", got)
	}
	all, def := tool.ProvisionItems()
	if strings.Join(all, ",") != "config,agents-md,prompts,skills,rules" || strings.Join(def, ",") != "config,agents-md" {
		t.Errorf("ProvisionItems = %v %v", all, def)
	}
}

// La principal sin carpeta no sugiere `copysse account add default`.
func TestCheckAccountHomeHints(t *testing.T) {
	base := env(t)
	missing := filepath.Join(base, "nada")
	err := CheckAccountHome(domain.Account{Name: domain.DefaultAccount, Home: missing, IsDefault: true})
	if !errors.Is(err, ErrNoHome) || strings.Contains(err.Error(), "account add") {
		t.Errorf("principal: %v", err)
	}
	err = CheckAccountHome(domain.Account{Name: "w", Home: missing})
	if !errors.Is(err, ErrNoHome) || !strings.Contains(err.Error(), "account add w -t codex") {
		t.Errorf("cuenta extra: %v", err)
	}
}
