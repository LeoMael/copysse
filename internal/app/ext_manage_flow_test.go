package app_test

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"copysse/internal/app"
	"copysse/internal/domain"
	"copysse/internal/fsplan"
)

func pick(refs ...string) app.ExtPick {
	p := app.ExtPick{Target: claudeMain}
	for _, r := range refs {
		k, n, _ := strings.Cut(r, ":")
		p.Refs = append(p.Refs, domain.ExtRef{Kind: domain.ExtKind(k), Name: n})
	}
	return p
}

func TestSkillsShow(t *testing.T) {
	m := newFlow(t).machine("A")
	secret := "sk-ant-" + strings.Repeat("A1b2", 8)
	dir := m.skill("revisar", skillBody+"token "+secret+"\x1b[2J\n", "check.sh")
	fuera := filepath.Join(m.home, "secreto.txt")
	mustDo(t, os.WriteFile(fuera, []byte("de fuera"), 0o600), os.Symlink(fuera, filepath.Join(dir, "enlace.txt")),
		os.WriteFile(filepath.Join(dir, "logo.png"), []byte{0x89, 'P', 0, 1}, 0o644),
		os.WriteFile(filepath.Join(dir, "largo.md"), []byte(strings.Repeat("ñandú ", 60000)), 0o644))
	s, ctx := m.graph().Skills, context.Background()
	r, err := s.Show(ctx, app.ExtShowRequest{Pick: pick("skill:revisar")})
	if err != nil {
		t.Fatal(err)
	}
	if r.Content == nil || r.Content.Path != "SKILL.md" || !r.Content.Redacted || strings.Contains(r.Content.Text, secret) {
		t.Fatalf("contenido: %+v", r.Content)
	}
	if len(r.Files) != 4 || len(r.Code) != 1 || r.Favorite {
		t.Fatalf("archivos: %+v %v", r.Files, r.Code)
	}
	show := func(file string) (*app.ExtContent, error) {
		r, err := s.Show(ctx, app.ExtShowRequest{Pick: pick("skill:revisar"), File: file})
		if err != nil {
			return nil, err
		}
		return r.Content, nil
	}
	if c, err := show("logo.png"); err != nil || !c.Binary || c.Text != "" {
		t.Fatalf("binario: %+v %v", c, err)
	}
	if c, err := show("largo.md"); err != nil || !c.Truncated || len(c.Text) > 256<<10 || strings.ContainsRune(c.Text, '�') {
		t.Fatalf("largo: %v", err)
	}
	for _, bad := range []string{"enlace.txt", "../revisar/SKILL.md", "/etc/passwd", "no", "scripts"} {
		if _, err := show(bad); !errors.Is(err, app.ErrUsage) {
			t.Errorf("%s: %v", bad, err)
		}
	}
	if _, err := s.Show(ctx, app.ExtShowRequest{Pick: pick("skill:nada")}); !errors.Is(err, app.ErrExtNotFound) {
		t.Fatalf("no está: %v", err)
	}
}

func (m *flowMachine) rm(refs ...string) (*app.ExtRemoveResult, error) {
	return m.graph().Skills.Remove(context.Background(), app.ExtRemoveRequest{Pick: pick(refs...)}, gate(true))
}

func TestSkillsTrash(t *testing.T) {
	m := newFlow(t).machine("A")
	ctx := context.Background()
	dir := m.skill("revisar", skillBody, "check.sh")
	m.skill("otra", "---\nname: otra\ndescription: x\n---\n")
	cmd := filepath.Join(m.home, ".claude", "commands", "a", "b.md")
	mustDo(t, os.MkdirAll(filepath.Dir(cmd), 0o755), os.WriteFile(cmd, []byte("haz algo"), 0o640))
	var nc *app.NeedsConfirmation
	_, err := m.graph().Skills.Remove(ctx, app.ExtRemoveRequest{Pick: pick("skill:revisar")}, gate(false))
	if !errors.As(err, &nc) || nc.Missing[0].ID != domain.ConfirmExtRm || nc.Missing[0].Danger {
		t.Fatalf("sin -y: %v", err)
	}
	if r, err := m.graph().Skills.Remove(ctx, app.ExtRemoveRequest{Pick: pick("skill:revisar"), DryRun: true}, gate(false)); err != nil || len(r.Removed) != 0 {
		t.Fatalf("dry-run: %v", err)
	}
	r, err := m.rm("skill:revisar", "command:a/b")
	if err != nil || len(r.Removed) != 2 {
		t.Fatalf("%+v %v", r, err)
	}
	if _, err := os.Lstat(dir); err == nil {
		t.Fatal("sigue en su sitio")
	}
	trash := filepath.Join(m.home, ".config", "copysse", "ext-trash")
	for _, p := range []string{trash, filepath.Join(trash, r.Removed[0].ID)} {
		if fi, err := os.Stat(p); err != nil || fi.Mode().Perm() != 0o700 {
			t.Fatalf("%s: %v %v", p, fi, err)
		}
	}
	if fi, err := os.Stat(filepath.Join(trash, r.Removed[0].ID, "meta.json")); err != nil || fi.Mode().Perm() != 0o600 {
		t.Fatalf("meta: %v %v", fi, err)
	}
	s := m.graph().Skills
	tl, err := s.TrashList(ctx)
	mustDo(t, err)
	list := tl.Items
	if len(list) != 2 || list[0].Damaged || list[0].Expires().Sub(list[0].DeletedAt) < 30*24*time.Hour {
		t.Fatalf("%+v %v", list, err)
	}
	// Restaurar nunca pisa.
	m.skill("revisar", skillBody+"nueva\n")
	if _, err := s.TrashRestore(ctx, []string{r.Removed[0].ID}, false); !errors.Is(err, fsplan.ErrExists) {
		t.Fatalf("pisó: %v", err)
	}
	if m.skillText("revisar") != skillBody+"nueva\n" {
		t.Fatal("se pisó la nueva")
	}
	mustDo(t, os.RemoveAll(dir))
	if out, err := s.TrashRestore(ctx, []string{r.Removed[0].ID, "command:a/b"}, false); err != nil || len(out) != 2 {
		t.Fatalf("%v %v", out, err)
	}
	fi, err := os.Stat(filepath.Join(dir, "scripts", "check.sh"))
	if err != nil || fi.Mode().Perm() != 0o755 {
		t.Fatalf("permisos: %v %v", fi, err)
	}
	if fi, err := os.Stat(cmd); err != nil || fi.Mode().Perm() != 0o640 {
		t.Fatalf("command: %v %v", fi, err)
	}
	if ents, _ := os.ReadDir(trash); len(ents) != 0 {
		t.Fatalf("quedan restos: %v", ents)
	}
	if _, err := s.TrashRestore(ctx, []string{"x-no"}, false); !errors.Is(err, app.ErrUsage) {
		t.Fatalf("%v", err)
	}
}

func TestSkillsTrashEmpty(t *testing.T) {
	m := newFlow(t).machine("A")
	ctx := context.Background()
	m.skill("revisar", skillBody)
	if _, err := m.rm("skill:revisar"); err != nil {
		t.Fatal(err)
	}
	s := m.graph().Skills
	var nc *app.NeedsConfirmation
	if _, err := s.TrashEmpty(ctx, app.ExtTrashEmptyRequest{}, gate(true)); !errors.As(err, &nc) || !nc.Missing[0].Danger || nc.Missing[0].ID != "trash_empty" {
		t.Fatalf("-y no basta: %v", err)
	}
	if r, err := s.TrashEmpty(ctx, app.ExtTrashEmptyRequest{OlderThan: time.Hour}, gate(true, "trash_empty")); err != nil || len(r.Deleted) != 0 {
		t.Fatalf("reciente: %+v %v", r, err)
	}
	if r, err := s.TrashEmpty(ctx, app.ExtTrashEmptyRequest{}, gate(false, "trash_empty")); err != nil || len(r.Deleted) != 1 {
		t.Fatalf("%+v %v", r, err)
	}
	if l, err := s.TrashList(ctx); err != nil || len(l.Items) != 0 {
		t.Fatalf("%v %v", l, err)
	}
}

// Solo lo tuyo: ni instrucciones, ni proyecto, ni nube.
func TestSkillsRemoveRejects(t *testing.T) {
	m := newFlow(t).machine("A")
	home := filepath.Join(m.home, ".claude")
	mustDo(t, os.MkdirAll(filepath.Join(home, "skills", "synced", "b", "nube"), 0o755),
		os.WriteFile(filepath.Join(home, "skills", "synced", "b", "manifest.json"), []byte(`{"lastUpdated":1,"skills":[{"name":"nube","description":"x"}]}`), 0o644),
		os.WriteFile(filepath.Join(home, "CLAUDE.md"), []byte("reglas"), 0o644),
		os.MkdirAll(filepath.Join(m.proj, ".claude", "skills", "proy"), 0o755),
		os.WriteFile(filepath.Join(m.proj, ".claude", "skills", "proy", "SKILL.md"), []byte(skillBody), 0o644))
	for _, ref := range []string{"rule:instructions", "skill:nube"} {
		if _, err := m.rm(ref); !errors.Is(err, app.ErrExtNotYours) {
			t.Errorf("%s: %v", ref, err)
		}
	}
	p := pick("skill:proy")
	p.Project = m.proj
	if _, err := m.graph().Skills.Remove(context.Background(), app.ExtRemoveRequest{Pick: p}, gate(true)); !errors.Is(err, app.ErrExtNotYours) {
		t.Errorf("proyecto: %v", err)
	}
	// Una que falla y ninguna se mueve.
	m.skill("revisar", skillBody)
	if _, err := m.rm("skill:revisar", "rule:instructions"); err == nil || m.skillText("revisar") == "" {
		t.Fatalf("todas o ninguna: %v", err)
	}
}

// Lo del equipo avisa de que afecta a todas las cuentas; si está también en
// la cuenta, hay que decir cuál.
func TestSkillsRemoveMachine(t *testing.T) {
	m := newFlow(t).machine("A")
	ctx := context.Background()
	m.skillIn(".agents", "comun", "---\nname: comun\ndescription: x\n---\n")
	m.skillIn(".codex", "comun", "---\nname: comun\ndescription: y\n---\n")
	p := pick("skill:comun")
	p.Target = app.Target{Tool: domain.ToolCodex}
	s := m.graph().Skills
	if _, err := s.Remove(ctx, app.ExtRemoveRequest{Pick: p}, gate(true)); !errors.Is(err, app.ErrUsage) {
		t.Fatalf("ambigua: %v", err)
	}
	p.Scope = domain.ScopeMachine
	r, err := s.Remove(ctx, app.ExtRemoveRequest{Pick: p}, gate(true))
	if err != nil || len(r.Preview.Warnings) != 1 || r.Preview.Warnings[0].Code != domain.WarnMachineScope {
		t.Fatalf("%+v %v", r, err)
	}
	if _, err := os.Stat(filepath.Join(m.home, ".codex", "skills", "comun")); err != nil {
		t.Fatal("se llevó la de la cuenta")
	}
	if out, err := s.TrashRestore(ctx, []string{r.Removed[0].ID}, false); err != nil || len(out) != 1 {
		t.Fatalf("%v", err)
	}
	if _, err := os.Stat(filepath.Join(m.home, ".agents", "skills", "comun", "SKILL.md")); err != nil {
		t.Fatal(err)
	}
}

// Una skill que es un enlace: se mueve el enlace, nunca lo que señala.
func TestSkillsRemoveLink(t *testing.T) {
	m := newFlow(t).machine("A")
	real := filepath.Join(m.home, "dotfiles", "enlazada")
	skills := filepath.Join(m.home, ".claude", "skills")
	mustDo(t, os.MkdirAll(real, 0o755), os.WriteFile(filepath.Join(real, "SKILL.md"), []byte("---\nname: e\ndescription: x\n---\n"), 0o644),
		os.MkdirAll(skills, 0o755), os.Symlink(real, filepath.Join(skills, "enlazada")))
	r, err := m.rm("skill:enlazada")
	if err != nil || !r.Removed[0].Link {
		t.Fatalf("%+v %v", r, err)
	}
	if _, err := os.Stat(filepath.Join(real, "SKILL.md")); err != nil {
		t.Fatal("se tocó lo enlazado")
	}
	if _, err := m.graph().Skills.TrashRestore(context.Background(), []string{"skill:enlazada"}, false); err != nil {
		t.Fatal(err)
	}
	if fi, err := os.Lstat(filepath.Join(skills, "enlazada")); err != nil || fi.Mode()&os.ModeSymlink == 0 {
		t.Fatalf("%v %v", fi, err)
	}
}

// Unos datos de la papelera cambiados no hacen que restaurar escriba fuera.
func TestSkillsRestoreHostileMeta(t *testing.T) {
	m := newFlow(t).machine("A")
	m.skill("revisar", skillBody)
	r, err := m.rm("skill:revisar")
	if err != nil {
		t.Fatal(err)
	}
	meta := filepath.Join(m.home, ".config", "copysse", "ext-trash", r.Removed[0].ID, "meta.json")
	orig, err := os.ReadFile(meta)
	mustDo(t, err)
	skills := filepath.Join(m.home, ".claude", "skills")
	for _, p := range []string{filepath.Join(m.home, ".bashrc.d"), skills, filepath.Join(skills, "a", "b"), filepath.Join(skills, ".trash"),
		filepath.Join(m.home, ".claude", "commands", "x")} {
		mustDo(t, os.WriteFile(meta, []byte(strings.Replace(string(orig), r.Removed[0].Path, p, 1)), 0o600))
		if _, err := m.graph().Skills.TrashRestore(context.Background(), []string{r.Removed[0].ID}, false); err == nil {
			t.Errorf("%s: se restauró", p)
		}
	}
	mustDo(t, os.WriteFile(meta, []byte("{"), 0o600))
	// N5: lo ilegible se ve, y vaciar lo quita con su confirmación de peligro.
	s, ctx := m.graph().Skills, context.Background()
	l, err := s.TrashList(ctx)
	if err != nil || len(l.Items) != 0 || len(l.Broken) != 1 || len(l.Warnings) != 1 || !strings.Contains(l.Warnings[0].Text, l.Broken[0].Path) {
		t.Fatalf("ilegible: %+v %v", l, err)
	}
	var nc *app.NeedsConfirmation
	if _, err := s.TrashEmpty(ctx, app.ExtTrashEmptyRequest{}, gate(true)); !errors.As(err, &nc) || !nc.Missing[0].Danger ||
		!strings.Contains(nc.Missing[0].Text, "1 entrada que no se puede leer") {
		t.Fatalf("vaciar: %v", err)
	}
	if e, err := s.TrashEmpty(ctx, app.ExtTrashEmptyRequest{OlderThan: time.Hour}, gate(true)); err != nil || len(e.Broken) != 0 {
		t.Fatalf("reciente: %+v %v", e, err)
	}
	e, err := s.TrashEmpty(ctx, app.ExtTrashEmptyRequest{}, gate(false, domain.ConfirmExtTrashEmpty))
	if err != nil || len(e.Broken) != 1 || len(e.Deleted) != 0 {
		t.Fatalf("vaciar: %+v %v", e, err)
	}
	if l, err := s.TrashList(ctx); err != nil || len(l.Broken)+len(l.Warnings) != 0 {
		t.Fatalf("%+v %v", l, err)
	}
}

// M4: pasada su fecha nada se borra al mirar la papelera ni en el primer rm (el
// reloj puede estar mal); se avisa, y aún se puede restaurar o vaciar.
func TestSkillsTrashExpires(t *testing.T) {
	m := newFlow(t).machine("A")
	ctx := context.Background()
	m.skill("revisar", skillBody)
	m.skill("otra", "---\nname: otra\ndescription: x\n---\n")
	r, err := m.rm("skill:revisar", "skill:otra")
	mustDo(t, err)
	trash := filepath.Join(m.home, ".config", "copysse", "ext-trash")
	at := r.Removed[1].DeletedAt.UTC()
	old := at.AddDate(0, 0, -31)
	meta := filepath.Join(trash, r.Removed[1].ID, "meta.json")
	data, err := os.ReadFile(meta)
	mustDo(t, err)
	id := strings.Replace(r.Removed[1].ID, at.Format("20060102-150405"), old.Format("20060102-150405"), 1)
	mustDo(t, os.WriteFile(meta, []byte(strings.Replace(string(data), at.Format(time.RFC3339), old.Format(time.RFC3339), 1)), 0o600))
	s := m.graph().Skills
	// Solo lo dice el manifiesto: la fecha de su archivo y la de su id mandan.
	if l, err := s.TrashList(ctx); err != nil || len(l.Items) != 2 || len(l.Warnings) != 0 {
		t.Fatalf("%+v %v", l, err)
	}
	mustDo(t, os.Chtimes(meta, old, old), os.Rename(filepath.Join(trash, r.Removed[1].ID), filepath.Join(trash, id)))
	for range 2 {
		if l, err := s.TrashList(ctx); err != nil || len(l.Items) != 2 || len(l.Warnings) != 1 || l.Warnings[0].Code != domain.WarnTrashHeld {
			t.Fatalf("%+v %v", l, err)
		}
	}
	for _, n := range []string{"tercera", "cuarta"} {
		m.skill(n, "---\nname: "+n+"\ndescription: x\n---\n")
		if _, err := m.rm("skill:" + n); err != nil {
			t.Fatal(err)
		}
	}
	if e, err := s.TrashEmpty(ctx, app.ExtTrashEmptyRequest{OlderThan: 24 * time.Hour, DryRun: true}, gate(false)); err != nil || len(e.Preview.Items) != 1 {
		t.Fatalf("vaciar por antigüedad: %+v %v", e, err)
	}
	if _, err := s.TrashRestore(ctx, []string{id, r.Removed[0].ID}, false); err != nil || m.skillText("otra") == "" || m.skillText("revisar") == "" {
		t.Fatalf("%v", err)
	}
}
