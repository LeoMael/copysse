package claude

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"

	"copysse/internal/app"
	"copysse/internal/domain"
	"copysse/internal/fsplan"
	"copysse/internal/infra/extfs"
)

// builder acumula el plan de una copia.
type builder struct {
	from, to string
	copied   map[string]bool
	pp       *app.ProvisionPlan
}

// PlanProvision describe qué copiar de from a to (claves de provisionItems):
// ajustes, hooks, CLAUDE.md, skills, agents y commands, con las rutas de
// settings.json reescritas a la carpeta nueva (app.AccountProvisioner).
// De skills/ no se copian synced/ ni .trash/ (caché de claude.ai y su
// papelera). Nunca se copia nada fuera de esa lista: ni .credentials.json, ni
// .claude.json, ni projects/, history.jsonl, sessions/ o file-history/.
// No escribe nada: la carpeta de to la crea app antes de ejecutar el plan,
// y todos los destinos usan fsplan.FailIfExists.
func (t *Tool) PlanProvision(ctx context.Context, from, to domain.Account, items []string) (*app.ProvisionPlan, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	keys, err := normalizeItems(items)
	if err != nil || len(keys) == 0 {
		return &app.ProvisionPlan{}, err
	}
	if err := checkHomes(from, to); err != nil {
		return nil, err
	}
	b := &builder{from: from.Home, to: to.Home, copied: map[string]bool{}, pp: &app.ProvisionPlan{}}
	var todo []provisionItem
	for _, k := range keys {
		it, _ := provisionItemByKey(k)
		ok, err := b.inspect(it)
		if err != nil {
			return nil, err
		}
		if ok {
			todo = append(todo, it)
		}
	}
	for _, it := range todo {
		if err := b.add(it); err != nil {
			return nil, err
		}
	}
	t.addProvisionWarnings(b)
	return b.pp, nil
}

func (t *Tool) addProvisionWarnings(b *builder) {
	goos, getenv := t.goos, t.getenv
	if goos == "" {
		goos = runtime.GOOS
	}
	if getenv == nil {
		getenv = os.Getenv
	}
	b.pp.Warnings = append(b.pp.Warnings, settingsWithoutHooks(b.from, b.copied)...)
	b.pp.Warnings = append(b.pp.Warnings, shHooksWarning(goos, getenv, b.from, b.copied)...)
	if it, ok := provisionItemByKey("skills"); ok && b.copied[it.Key] {
		b.pp.Warnings = append(b.pp.Warnings, extfs.PluginWarnings(filepath.Join(b.from, it.Path), it.Skip...)...)
	}
}

// normalizeItems valida las claves y quita repetidas.
func normalizeItems(items []string) ([]string, error) {
	seen := map[string]bool{}
	var keys []string
	for _, k := range items {
		if seen[k] {
			continue
		}
		if _, ok := provisionItemByKey(k); !ok {
			return nil, unknownItem(k)
		}
		seen[k] = true
		keys = append(keys, k)
	}
	return keys, nil
}

func checkHomes(from, to domain.Account) error {
	if to.Home == "" || !filepath.IsAbs(to.Home) {
		return fmt.Errorf("la carpeta de la cuenta nueva no es una ruta absoluta: %q", to.Home)
	}
	if fi, err := os.Stat(from.Home); from.Home == "" || err != nil || !fi.IsDir() {
		return fmt.Errorf("no existe la carpeta de la cuenta de origen %s (%s)", from.Name, from.Home)
	}
	return nil
}

// inspect comprueba un elemento en el origen: false si falta (se omite).
func (b *builder) inspect(it provisionItem) (bool, error) {
	src := filepath.Join(b.from, it.Path)
	fi, err := os.Stat(src)
	if errors.Is(err, os.ErrNotExist) {
		b.pp.Missing = append(b.pp.Missing, it.Path)
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("comprobar %s: %w", src, err)
	}
	if it.Dir != fi.IsDir() {
		kind := "un archivo"
		if it.Dir {
			kind = "una carpeta"
		}
		return false, fmt.Errorf("%s no es %s", src, kind)
	}
	b.copied[it.Key] = true
	b.pp.Items = append(b.pp.Items, it.Path)
	return true, nil
}

// add añade al plan las operaciones de un elemento presente.
func (b *builder) add(it provisionItem) error {
	src, dst := filepath.Join(b.from, it.Path), filepath.Join(b.to, it.Path)
	if it.Dir {
		return b.addTree(src, dst, it.Skip)
	}
	fi, err := os.Stat(src)
	if err != nil {
		return fmt.Errorf("comprobar %s: %w", src, err)
	}
	put := fsplan.Put{Dst: dst, Src: src, Perm: fi.Mode().Perm(), Policy: fsplan.FailIfExists}
	if it.Key == "settings" {
		job, data, err := b.settingsJob(src)
		if err != nil {
			return err
		}
		put.Transform = job.transform()
		b.pp.Warnings = append(b.pp.Warnings, job.warnings(data)...)
	}
	b.pp.Install.Ops = append(b.pp.Install.Ops, put)
	return nil
}

// settingsJob prepara la reescritura de settings.json con los elementos
// que de verdad se copian.
func (b *builder) settingsJob(src string) (settingsJob, []byte, error) {
	data, err := os.ReadFile(src)
	if err != nil {
		return settingsJob{}, nil, fmt.Errorf("leer %s: %w", src, err)
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return settingsJob{}, nil, fmt.Errorf("no sé cuál es la carpeta personal: %w", err)
	}
	job := settingsJob{srcDir: b.from, dstDir: b.to, home: home}
	for _, k := range []string{"hooks", "skills", "agents", "commands", "claude-md"} {
		if b.copied[k] {
			it, _ := provisionItemByKey(k)
			job.items = append(job.items, it.Path)
		}
	}
	return job, data, nil
}
