package claude

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"copysse/internal/app"
	"copysse/internal/domain"
	"copysse/internal/fsplan"
	"copysse/internal/infra/installer"
)

// extHome crea la carpeta de una cuenta de Claude con extensiones de usuario
// (y lo que no lo es: synced, .trash y un plugin). Devuelve la cuenta.
func extHome(t testing.TB, base, name string) domain.Account {
	t.Helper()
	home := filepath.Join(base, "home", ".claude-"+name)
	write(t, filepath.Join(home, "skills", "alpha", "SKILL.md"), "---\nname: alpha\ndescription: Hace alfa\n---\ncuerpo\n")
	writeExec(t, filepath.Join(home, "skills", "alpha", "scripts", "run.sh"), "#!/bin/sh\necho hola\n")
	write(t, filepath.Join(home, "skills", "beta", "SKILL.md"), "---\nname: beta\ndescription: Hace beta\n---\n")
	write(t, filepath.Join(home, "skills", "beta", "ref", "notas.md"), "notas\n")
	write(t, filepath.Join(home, "commands", "hola.md"), "---\ndescription: Saluda\n---\nDi hola\n")
	write(t, filepath.Join(home, "commands", "git", "sync.md"), "---\ndescription: Sincroniza\n---\ngit pull\n")
	write(t, filepath.Join(home, "agents", "revisor.md"), "---\nname: revisor\ndescription: Revisa código\ntools: Read, Grep\n---\nRevisa.\n")
	write(t, filepath.Join(home, "agents", "con-mcp.md"), "---\nname: con-mcp\ndescription: Usa MCP\nmcpServers:\n  x:\n    command: x\n---\n")
	write(t, filepath.Join(home, "CLAUDE.md"), "# Reglas\nSé breve.\n")
	// Lo que no es del usuario.
	write(t, filepath.Join(home, "skills", "synced", "b1_u1", "docs", "SKILL.md"), "---\nname: docs\n---\n")
	write(t, filepath.Join(home, "skills", "synced", "b1_u1", "manifest.json"),
		`{"lastUpdated":10,"skills":[{"skillId":"s1","name":"docs","description":"Docs de la nube","source":"cli","updatedAt":"2026-11-01"}]}`)
	write(t, filepath.Join(home, "skills", ".trash", "vieja", "SKILL.md"), "---\nname: vieja\n---\n")
	write(t, filepath.Join(home, "plugins", "cache", "mkt", "plug", "skills", "delplugin", "SKILL.md"), "---\nname: delplugin\n---\n")
	return domain.Account{Tool: domain.ToolClaude, Name: name, Home: home}
}

func writeExec(t testing.TB, p, data string) {
	t.Helper()
	write(t, p, data)
	if err := os.Chmod(p, 0o755); err != nil {
		t.Fatal(err)
	}
}

// listExt lista las extensiones de acc.
func listExt(t testing.TB, tool *Tool, acc domain.Account, q app.ExtQuery) app.ExtList {
	t.Helper()
	l, err := tool.ListExtensions(context.Background(), acc, q)
	if err != nil {
		t.Fatalf("ListExtensions: %v", err)
	}
	return l
}

// extByKey busca una fila por clave y origen.
func extByKey(items []domain.Extension, key string, origin domain.ExtOrigin) (domain.Extension, bool) {
	for _, e := range items {
		if e.Key == key && e.Origin == origin {
			return e, true
		}
	}
	return domain.Extension{}, false
}

func refOf(e domain.Extension) domain.ExtRef {
	return domain.ExtRef{Kind: e.Kind, Name: e.Name, Origin: e.Origin, Project: e.Project}
}

// readExt lee una extensión de usuario por clave.
func readExt(t testing.TB, tool *Tool, acc domain.Account, kind domain.ExtKind, name string) domain.ExtPayload {
	t.Helper()
	ps, _, err := tool.ReadExtensions(context.Background(), acc, []domain.ExtRef{{Kind: kind, Name: name, Origin: domain.OriginUser}})
	if err != nil || len(ps) != 1 {
		t.Fatalf("ReadExtensions(%s %s): %v (%d cargas)", kind, name, err, len(ps))
	}
	return ps[0]
}

// planExt planifica la instalación de ps en acc.
func planExt(t testing.TB, tool *Tool, acc domain.Account, ps []domain.ExtPayload, req app.ExtInstallRequest) *app.ExtInstallPlan {
	t.Helper()
	plan, err := tool.PlanExtensionInstall(context.Background(), acc, ps, req)
	if err != nil {
		t.Fatalf("PlanExtensionInstall: %v", err)
	}
	return plan
}

// applyExt ejecuta el plan como lo hace app.Installer.
func applyExt(t testing.TB, plan *app.ExtInstallPlan) *fsplan.Result {
	t.Helper()
	res, err := (installer.Installer{}).Apply(context.Background(), plan.Install, fsplan.ApplyOptions{BackupRoot: t.TempDir()})
	if err != nil {
		t.Fatalf("aplicar el plan: %v", err)
	}
	return res
}

func itemFor(plan *app.ExtInstallPlan, key string) (app.ExtInstallItem, bool) {
	for _, it := range plan.Summary.Items {
		if it.Key == key {
			return it, true
		}
	}
	return app.ExtInstallItem{}, false
}

func hasWarn(ws []domain.Warning, code string) bool {
	for _, w := range ws {
		if w.Code == code {
			return true
		}
	}
	return false
}
