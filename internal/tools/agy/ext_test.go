package agy

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"copysse/internal/app"
	"copysse/internal/app/contracttest"
	"copysse/internal/domain"
	"copysse/internal/fsplan"
	"copysse/internal/infra/installer"
)

// gem es un ~/.gemini simulado: <root>/antigravity-cli (datos) y
// <root>/config (extensiones).
type gem struct {
	root string
	acc  domain.Account
}

func newGem(t testing.TB) gem {
	t.Helper()
	root := filepath.Join(t.TempDir(), "gemini")
	dir := filepath.Join(root, "antigravity-cli")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	return gem{root: root, acc: account(dir)}
}

// cfg es una ruta bajo ~/.gemini/config.
func (g gem) cfg(parts ...string) string {
	return filepath.Join(append([]string{g.root, "config"}, parts...)...)
}

func skillMD(name, desc string) string {
	return "---\nname: " + name + "\ndescription: " + desc + "\n---\nCuerpo de la skill.\n"
}

func ruleMD(trigger string) string {
	return "---\ntrigger: " + trigger + "\ndescription: una regla\n---\nUsa tabuladores.\n"
}

// fillGem deja una configuración de agy con una skill con script, dos reglas
// (una con trigger y GEMINI.md suelto), un agente y carpetas que no son
// skills de usuario.
func fillGem(t testing.TB, g gem) {
	t.Helper()
	write(t, g.cfg("skills", "alpha", skillFile), skillMD("alpha", "Hace alfa"))
	write(t, g.cfg("skills", "alpha", "scripts", "run.sh"), "echo hola")
	write(t, g.cfg("rules", "estilo.md"), ruleMD("always_on"))
	write(t, filepath.Join(g.root, "GEMINI.md"), "Responde en español.\n")
	write(t, g.cfg("agents", "revisor.md"), "---\ndescription: revisa\n---\nRevisa.\n")
	for _, d := range []string{"builtin", "mcp", "implicit", "plugin_data", "cache"} {
		write(t, g.cfg("skills", d, skillFile), skillMD(d, "no es de usuario"))
	}
}

func TestExtContract(t *testing.T) {
	contracttest.TestExtensions(t, func(t testing.TB) (app.Tool, domain.Account, contracttest.ExtFixture) {
		src, dst := newGem(t), newGem(t)
		fillGem(t, src)
		return New(), src.acc, contracttest.ExtFixture{
			Keys:      []string{"skill:alpha", "rule:estilo", "rule:instructions", "agent:revisor"},
			NewTarget: func(testing.TB) domain.Account { return dst.acc },
			Roots:     []string{src.root, dst.root},
		}
	})
}

// applyExt ejecuta el plan con el instalador real y devuelve el resultado y
// la carpeta de respaldo.
func applyExt(t *testing.T, p *app.ExtInstallPlan) (*fsplan.Result, string) {
	t.Helper()
	backup := filepath.Join(t.TempDir(), "respaldo")
	r, err := installer.Installer{}.Apply(bg, p.Install, fsplan.ApplyOptions{BackupRoot: backup})
	if err != nil {
		t.Fatal(err)
	}
	return r, backup
}

func readFile(t testing.TB, p string) string {
	t.Helper()
	b, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func exists2(p string) bool {
	_, err := os.Lstat(p)
	return err == nil
}

func hasWarn(ws []domain.Warning, code, sub string) bool {
	for _, w := range ws {
		if w.Code == code && strings.Contains(w.Text, sub) {
			return true
		}
	}
	return false
}

func itemFor(p *app.ExtInstallPlan, key string) (app.ExtInstallItem, bool) {
	for _, it := range p.Summary.Items {
		if it.Key == key {
			return it, true
		}
	}
	return app.ExtInstallItem{}, false
}

func foreignPayload(tool domain.ToolID, kind domain.ExtKind, name string, files ...domain.PayloadFile) domain.ExtPayload {
	return domain.ExtPayload{Files: files, Ext: domain.Extension{Tool: tool, Kind: kind, Name: name,
		Key: domain.ExtKey(kind, name), Origin: domain.OriginUser, Transfer: domain.TransferFiles}}
}

func pfile(p, data string) domain.PayloadFile {
	return domain.PayloadFile{Path: p, Mode: 0o644, Data: []byte(data)}
}
