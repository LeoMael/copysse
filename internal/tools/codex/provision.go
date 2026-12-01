package codex

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"copysse/internal/app"
	"copysse/internal/domain"
	"copysse/internal/fsplan"
	"copysse/internal/infra/extfs"
	"copysse/internal/infra/text"
)

// ProvisionItem es algo de la configuración que se puede copiar a una
// cuenta nueva. La lista es cerrada: nunca se copian auth.json, sesiones,
// índices ni bases SQLite.
type ProvisionItem struct {
	Key  string // nombre en --copy
	Path string // relativo a CODEX_HOME
	Dir  bool
}

// ProvisionItems son los elementos que PlanProvision sabe copiar.
var ProvisionItems = []ProvisionItem{
	{"config", ConfigFile, false},
	{"agents-md", "AGENTS.md", false},
	{"prompts", "prompts", true},
	{"skills", "skills", true},
	{"rules", "rules", true},
}

// defaultProvision es lo que se copia si no se indica --copy.
var defaultProvision = []string{"config", "agents-md"}

// ProvisionItems son las claves de --copy y las que se copian por defecto
// (app.AccountProvisioner).
func (t *Tool) ProvisionItems() (all, defaults []string) {
	for _, it := range ProvisionItems {
		all = append(all, it.Key)
	}
	return all, append([]string(nil), defaultProvision...)
}

// SecretFiles es auth.json de la cuenta (app.SecretFiler).
func (t *Tool) SecretFiles(acc domain.Account) []string {
	if acc.Home == "" {
		return nil
	}
	return []string{filepath.Join(acc.Home, AuthFile)}
}

// PlanProvision describe la copia de la configuración pedida de from a to
// (cuya carpeta crea app.Accounts antes de aplicar el plan). No escribe nada.
func (t *Tool) PlanProvision(_ context.Context, from, to domain.Account, items []string) (*app.ProvisionPlan, error) {
	if from.Home == "" || to.Home == "" {
		return nil, errors.New("faltan las carpetas de origen o de destino")
	}
	plan := &app.ProvisionPlan{}
	for _, key := range items {
		it, err := provisionItem(key)
		if err != nil {
			return nil, err
		}
		src := filepath.Join(from.Home, it.Path)
		if exists, err := provisionSource(src, it.Dir); err != nil {
			return nil, err
		} else if !exists {
			plan.Missing = append(plan.Missing, key)
			continue
		}
		plan.Items = append(plan.Items, key)
		plan.Install.Ops = append(plan.Install.Ops, provisionOp(src, filepath.Join(to.Home, it.Path), it.Dir))
	}
	if containsKey(plan.Items, "skills") {
		plan.Warnings = append(plan.Warnings, extfs.PluginWarnings(filepath.Join(from.Home, "skills"), ".system")...)
	}
	if containsKey(plan.Items, "config") {
		plan.Warnings = append(plan.Warnings, warning(domain.WarnSensitive,
			"config.toml puede llevar claves de servidores MCP o variables de entorno: revísalo en la cuenta nueva"))
	}
	return plan, nil
}

func provisionItem(key string) (ProvisionItem, error) {
	var valid []string
	for _, it := range ProvisionItems {
		if it.Key == key {
			return it, nil
		}
		valid = append(valid, it.Key)
	}
	return ProvisionItem{}, fmt.Errorf("no sé copiar %q en Codex (opciones: %s)", text.Sanitize(key), strings.Join(valid, ","))
}

// provisionSource indica si src existe y es del tipo esperado.
func provisionSource(src string, dir bool) (bool, error) {
	fi, err := os.Stat(src)
	if errors.Is(err, fs.ErrNotExist) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("comprobar %s: %w", src, err)
	}
	if fi.IsDir() != dir {
		return false, fmt.Errorf("%s no es del tipo esperado (carpeta=%v)", src, dir)
	}
	return true, nil
}

func provisionOp(src, dst string, dir bool) fsplan.Op {
	if dir {
		return fsplan.PutTree{Dst: dst, Src: src, Policy: fsplan.FailIfExists}
	}
	return fsplan.Put{Dst: dst, Src: src, Policy: fsplan.FailIfExists}
}

func containsKey(list []string, key string) bool {
	for _, k := range list {
		if k == key {
			return true
		}
	}
	return false
}
