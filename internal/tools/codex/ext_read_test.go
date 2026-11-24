package codex

import (
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"copysse/internal/app"
	"copysse/internal/domain"
	"copysse/internal/infra/extkit"
)

func (e extEnv) read(t testing.TB, refs ...domain.ExtRef) ([]domain.ExtPayload, []domain.Warning) {
	t.Helper()
	ps, ws, err := e.tool.ReadExtensions(t.Context(), e.acc, refs)
	if err != nil {
		t.Fatalf("ReadExtensions: %v", err)
	}
	return ps, ws
}

func userRef(kind domain.ExtKind, name string) domain.ExtRef {
	return domain.ExtRef{Kind: kind, Name: name, Origin: domain.OriginUser}
}

// Una skill es su carpeta entera: agents/openai.yaml viaja, los scripts la
// marcan como código y el hash es el del catálogo.
func TestExtReadSkillTree(t *testing.T) {
	e := newExtEnv(t)
	dir := filepath.Join(e.acc.Home, "skills", "tool")
	write(t, filepath.Join(dir, "SKILL.md"), skillMd("tool", "una herramienta"))
	write(t, filepath.Join(dir, "agents", "openai.yaml"), "interface:\n  display_name: Tool\n")
	write(t, filepath.Join(dir, "references", "a.md"), "ref")
	write(t, filepath.Join(dir, "scripts", "run.sh"), "#!/bin/sh\n")
	write(t, filepath.Join(dir, ".DS_Store"), "basura")

	ps, _ := e.read(t, userRef(domain.ExtSkill, "tool"))
	if len(ps) != 1 {
		t.Fatalf("cargas = %d", len(ps))
	}
	p := ps[0]
	var paths []string
	for _, f := range p.Files {
		paths = append(paths, f.Path)
	}
	if strings.Join(paths, ",") != "SKILL.md,agents/openai.yaml,references/a.md,scripts/run.sh" {
		t.Errorf("archivos = %v", paths)
	}
	if !p.Ext.RunsCode || p.Ext.Tool != domain.ToolCodex || p.Ext.Key != "skill:tool" {
		t.Errorf("Ext = %+v", p.Ext)
	}
	rows := e.list(t, app.ExtQuery{}).Items
	if p.Ext.Hash != rows[0].Hash || extkit.HashTree(p.Files) != p.Ext.Hash {
		t.Errorf("hash de la carga %q != catálogo %q", p.Ext.Hash, rows[0].Hash)
	}
}

// Un enlace simbólico que sale de la skill no se sigue: se omite con aviso y
// el contenido ajeno no entra en la carga ni en el hash.
func TestExtReadSymlinkEscapes(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("los enlaces simbólicos necesitan permisos en Windows")
	}
	e := newExtEnv(t)
	dir := filepath.Join(e.acc.Home, "skills", "fuga")
	putSkill(t, filepath.Join(e.acc.Home, "skills"), "fuga", "fuga")
	secret := filepath.Join(e.base, "secreto.txt")
	write(t, secret, "SECRETO-AJENO")
	if err := os.Symlink(secret, filepath.Join(dir, "robo.txt")); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(e.base, filepath.Join(dir, "carpeta")); err != nil {
		t.Fatal(err)
	}
	write(t, filepath.Join(dir, "real.txt"), "ok")
	if err := os.Symlink("real.txt", filepath.Join(dir, "alias.txt")); err != nil {
		t.Fatal(err)
	}

	ps, warns := e.read(t, userRef(domain.ExtSkill, "fuga"))
	for _, f := range ps[0].Files {
		if strings.Contains(string(f.Data), "SECRETO-AJENO") || f.Path == "robo.txt" || strings.HasPrefix(f.Path, "carpeta") {
			t.Errorf("ha entrado %s", f.Path)
		}
	}
	if !hasWarn(warns, domain.WarnNotIncluded, "robo.txt") || !hasWarn(warns, domain.WarnNotIncluded, "carpeta") {
		t.Errorf("faltan avisos de enlaces omitidos: %+v", warns)
	}
	if !hasFile(ps[0].Files, "alias.txt") {
		t.Error("un enlace a un archivo de dentro sí se lee")
	}
}

func hasFile(files []domain.PayloadFile, p string) bool { return extkit.FileIndex(files, p) >= 0 }

// Un SKILL.md que es un enlace fuera de la carpeta tampoco se lee.
func TestExtReadSkillMdSymlinkEscapes(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("los enlaces simbólicos necesitan permisos en Windows")
	}
	e := newExtEnv(t)
	ajeno := filepath.Join(e.base, "ajeno.md")
	write(t, ajeno, skillMd("robada", "x"))
	dir := filepath.Join(e.acc.Home, "skills", "r")
	mkdir(t, dir)
	if err := os.Symlink(ajeno, filepath.Join(dir, "SKILL.md")); err != nil {
		t.Fatal(err)
	}
	got := e.list(t, app.ExtQuery{})
	if len(got.Items) != 0 || !hasWarn(got.Warnings, domain.WarnPartial, "enlace simbólico") {
		t.Errorf("la skill con SKILL.md fugado debe omitirse con aviso: %+v", got)
	}
}

// La skill de usuario se busca primero en la cuenta y luego en ~/.agents;
// la de proyecto, solo en su proyecto.
func TestExtReadWhereFound(t *testing.T) {
	e := newExtEnv(t)
	putSkill(t, filepath.Join(e.acc.Home, "skills"), "dup", "dup")
	write(t, filepath.Join(e.acc.Home, "skills", "dup", "propia.txt"), "cuenta")
	putSkill(t, e.shared, "dup", "dup")
	putSkill(t, e.shared, "solo-shared", "solo-shared")
	putSkill(t, filepath.Join(e.project, ".agents", "skills"), "p", "de-proyecto")

	ps, _ := e.read(t, userRef(domain.ExtSkill, "DUP"))
	if ps[0].Ext.Scope != domain.ScopeAccount || !hasFile(ps[0].Files, "propia.txt") {
		t.Errorf("gana la de la cuenta: %+v", ps[0].Ext)
	}
	ps, _ = e.read(t, userRef(domain.ExtSkill, "solo-shared"))
	if ps[0].Ext.Scope != domain.ScopeMachine || ps[0].Ext.Account != "" {
		t.Errorf("compartida: %+v", ps[0].Ext)
	}
	ref := domain.ExtRef{Kind: domain.ExtSkill, Name: "de-proyecto", Origin: domain.OriginProject, Project: e.project}
	ps, _ = e.read(t, ref)
	if ps[0].Ext.Scope != domain.ScopeProject || ps[0].Ext.Project != e.project {
		t.Errorf("proyecto: %+v", ps[0].Ext)
	}
	if _, _, err := e.tool.ReadExtensions(t.Context(), e.acc, []domain.ExtRef{userRef(domain.ExtSkill, "de-proyecto")}); !errors.Is(err, ErrExtNotFound) {
		t.Errorf("la de proyecto no es de usuario: %v", err)
	}
	ref.Project = ""
	if _, _, err := e.tool.ReadExtensions(t.Context(), e.acc, []domain.ExtRef{ref}); err == nil {
		t.Error("una skill de proyecto sin proyecto debe fallar")
	}
}

func TestExtReadPromptAndRule(t *testing.T) {
	e := newExtEnv(t)
	body := "---\ndescription: Revisa\nargument-hint: FILE\n---\nRevisa $1\n"
	write(t, filepath.Join(e.acc.Home, "prompts", "review.md"), body)
	write(t, filepath.Join(e.acc.Home, "AGENTS.md"), "# reglas\n")
	ps, _ := e.read(t, userRef(domain.ExtCommand, "Review"), userRef(domain.ExtRule, "AGENTS.md"))
	if len(ps) != 2 || len(ps[0].Files) != 1 || ps[0].Files[0].Path != "review.md" || string(ps[0].Files[0].Data) != body {
		t.Fatalf("prompt = %+v", ps[0])
	}
	if ps[0].Ext.Description != "Revisa" || ps[0].Ext.Kind != domain.ExtCommand || ps[0].Ext.RunsCode {
		t.Errorf("Ext del prompt = %+v", ps[0].Ext)
	}
	if ps[1].Ext.Kind != domain.ExtRule || ps[1].Files[0].Path != domain.ExtInstructionsFile || string(ps[1].Files[0].Data) != "# reglas\n" {
		t.Errorf("regla = %+v", ps[1])
	}
}

func TestExtReadErrors(t *testing.T) {
	e := newExtEnv(t)
	cases := []domain.ExtRef{
		userRef(domain.ExtSkill, "no-existe"),
		userRef(domain.ExtCommand, "no-existe"),
		userRef(domain.ExtRule, "AGENTS.md"),
		userRef(domain.ExtAgent, "x"),
		userRef(domain.ExtMCP, "x"),
		{Kind: domain.ExtSkill, Name: "x", Origin: domain.OriginSynced},
		{Kind: domain.ExtSkill, Name: "x", Origin: domain.OriginPlugin},
	}
	for _, ref := range cases {
		if _, _, err := e.tool.ReadExtensions(t.Context(), e.acc, []domain.ExtRef{ref}); !errors.Is(err, ErrExtNotFound) {
			t.Errorf("%s %s: err = %v", ref.Kind, ref.Name, err)
		}
	}
}
