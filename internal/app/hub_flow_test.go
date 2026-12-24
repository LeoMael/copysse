package app_test

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"copysse/internal/app"
	"copysse/internal/compose"
	"copysse/internal/domain"
	"copysse/internal/infra/secret"
)

// Pruebas de punta a punta del servidor sin contenedor: un ssh falso
// ejecuta la orden remota con sh en una carpeta que hace de servidor, como
// lo haría la shell de login. Dos HOME simulan dos equipos.

const (
	flowID    = "0a1b2c3d-4e5f-4a6b-8c7d-9e0f1a2b3c4d"
	flowPass  = "frase-del-espacio-123"
	flowDeliv = "frase-de-entrega-456"
)

type flow struct {
	t      *testing.T
	root   string
	server string
}

type flowMachine struct {
	f    *flow
	home string
	proj string
}

func newFlow(t *testing.T) *flow {
	if runtime.GOOS == "windows" {
		t.Skip("ssh falso en sh")
	}
	root := flowRoot(t)
	if r, err := filepath.EvalSymlinks(root); err == nil {
		root = r
	}
	f := &flow{t: t, root: root, server: filepath.Join(root, "servidor")}
	bin := filepath.Join(root, "bin")
	mustDo(t, os.MkdirAll(bin, 0o700), os.MkdirAll(f.server, 0o700))
	script := "#!/bin/sh\nwhile [ $# -gt 0 ]; do case $1 in --) shift; break;; -o|-i) shift 2;; *) shift;; esac; done\n" +
		"shift\ncd " + f.server + " && HOME=" + f.server + " exec sh -c \"$*\"\n"
	mustDo(t, os.WriteFile(filepath.Join(bin, "ssh"), []byte(script), 0o700))
	t.Setenv("PATH", bin+":/usr/bin:/bin")
	t.Setenv("CLAUDE_CONFIG_DIR", "")
	t.Setenv("CODEX_HOME", "")
	t.Setenv("XDG_RUNTIME_DIR", "")
	t.Setenv("GIT_CONFIG_NOSYSTEM", "1")
	return f
}

// flowRoot es t.TempDir, o una corta si la temporal tiene un nombre muy largo:
// la ruta del proyecto va dentro del nombre de una carpeta (255 como mucho) y
// Claude la resume si pasa de 200.
func flowRoot(t *testing.T) string {
	dir := t.TempDir()
	if runtime.GOOS == "windows" || len(dir) <= 120 {
		return dir
	}
	dir, err := os.MkdirTemp("/tmp", "prueba-")
	mustDo(t, err)
	t.Cleanup(func() { _ = os.RemoveAll(dir) })
	return dir
}

func mustDo(t *testing.T, errs ...error) {
	t.Helper()
	for _, err := range errs {
		if err != nil {
			t.Fatal(err)
		}
	}
}

func (f *flow) machine(name string) *flowMachine {
	m := &flowMachine{f: f, home: filepath.Join(f.root, name)}
	m.proj = filepath.Join(m.home, "proyectos", "web")
	mustDo(f.t, os.MkdirAll(m.proj, 0o755))
	return m
}

// use fija el entorno de este equipo.
func (m *flowMachine) use() {
	m.f.t.Setenv("HOME", m.home)
	m.f.t.Setenv("XDG_CONFIG_HOME", filepath.Join(m.home, ".config"))
	m.f.t.Setenv("XDG_STATE_HOME", filepath.Join(m.home, ".state"))
}

// graph construye el grafo de este equipo; lines son las frases de paso.
func (m *flowMachine) graph(lines ...string) *compose.Graph {
	m.use()
	in := filepath.Join(m.home, fmt.Sprintf("stdin-%d", time.Now().UnixNano()))
	mustDo(m.f.t, os.WriteFile(in, []byte(strings.Join(lines, "\n")+"\n"), 0o600))
	fh, err := os.Open(in)
	mustDo(m.f.t, err)
	m.f.t.Cleanup(func() { fh.Close() })
	g, err := compose.New(compose.Options{Version: "test", Prompt: &secret.Prompt{In: fh}, Batch: true, PassphraseStdin: true})
	mustDo(m.f.t, err)
	return g
}

func (m *flowMachine) chat(id, text string) string { return m.chatAt(id, m.proj, text) }

// chatAt es una conversación de Claude abierta en la carpeta cwd.
func (m *flowMachine) chatAt(id, cwd, text string) string {
	dir := filepath.Join(m.home, ".claude", "projects", strings.NewReplacer("/", "-", ".", "-", "_", "-", ":", "-").Replace(cwd))
	mustDo(m.f.t, os.MkdirAll(dir, 0o700))
	p := filepath.Join(dir, id+".jsonl")
	line := fmt.Sprintf(`{"type":"user","cwd":%q,"sessionId":%q,"message":{"role":"user","content":%q}}`+"\n", cwd, id, text)
	mustDo(m.f.t, os.WriteFile(p, []byte(line), 0o600))
	return p
}

func (m *flowMachine) appendTo(id, text string) {
	files, _ := filepath.Glob(filepath.Join(m.home, ".claude", "projects", "*", id+".jsonl"))
	if len(files) != 1 {
		m.f.t.Fatalf("no está %s", id)
	}
	fh, err := os.OpenFile(files[0], os.O_APPEND|os.O_WRONLY, 0)
	mustDo(m.f.t, err)
	defer fh.Close()
	fmt.Fprintf(fh, `{"type":"user","sessionId":%q,"message":{"role":"user","content":%q}}`+"\n", id, text)
}

func (m *flowMachine) has(s string) bool {
	files, _ := filepath.Glob(filepath.Join(m.home, ".claude", "projects", "*", "*.jsonl"))
	for _, f := range files {
		if b, _ := os.ReadFile(f); strings.Contains(string(b), s) {
			return true
		}
	}
	return false
}

func gate(yes bool, accept ...string) *app.ConfirmGate { return app.NewConfirmGate(yes, accept, nil) }

func (m *flowMachine) add(t *testing.T) *app.ServerAddResult {
	res, err := m.graph(flowPass).Servers.Add(context.Background(), app.ServerAddRequest{Server: domain.Server{Name: "vps", Target: "leo@vps"}, OpenPersonal: true}, nil)
	if err != nil {
		t.Fatal(err)
	}
	return res
}

func (m *flowMachine) push(t *testing.T, req app.PushRequest) *app.PushResult {
	t.Helper()
	if req.ProjectDir == "" {
		req.ProjectDir = m.proj
	}
	res, err := m.graph().Hub.Push(context.Background(), req, gate(true))
	if err != nil {
		t.Fatalf("push: %v", err)
	}
	return res
}

func (m *flowMachine) pull(t *testing.T, req app.PullRequest) *app.PullResult {
	t.Helper()
	if req.ProjectDir == "" {
		req.ProjectDir = m.proj
	}
	res, err := m.graph().Hub.Pull(context.Background(), req, gate(true))
	if err != nil {
		t.Fatalf("pull: %v", err)
	}
	return res
}

func TestHubFlowChats(t *testing.T) {
	f := newFlow(t)
	a, b := f.machine("A"), f.machine("B")
	if r := a.add(t); !r.Created {
		t.Fatal("el primer equipo crea el espacio")
	}
	if r := b.add(t); r.Created {
		t.Fatal("el segundo lo abre")
	}
	a.chat(flowID, "hola desde A")
	// Sin -y en modo --json: código 3 con la vista previa.
	_, err := a.graph().Hub.Push(context.Background(), app.PushRequest{ProjectDir: a.proj}, gate(false))
	var nc *app.NeedsConfirmation
	if !errors.As(err, &nc) || nc.Missing[0].ID != domain.ConfirmHubPush {
		t.Fatalf("push sin -y: %v", err)
	}
	if r := a.push(t, app.PushRequest{DryRun: true}); !r.DryRun || len(r.Pushed) != 0 || len(r.Preview.Chats) != 1 {
		t.Fatalf("dry-run: %+v", r)
	} else if got, want := r.Preview.Chats[0].Project.Name, filepath.Base(a.proj); got != want {
		// Prueba real en el VPS: la vista previa daba project.name vacío.
		t.Fatalf("dry-run: proyecto %q, quería %q", got, want)
	}
	if r := a.push(t, app.PushRequest{}); len(r.Pushed) != 1 || r.Rev != 1 {
		t.Fatalf("push A: %+v", r)
	}
	if r := a.push(t, app.PushRequest{}); r.Unchanged != 1 || len(r.Pushed) != 0 {
		t.Fatalf("segunda subida sin cambios: %+v", r)
	}
	list, err := b.graph().Hub.List(context.Background(), app.PullRequest{ProjectDir: b.proj})
	if err != nil || len(list.Chats) != 1 || list.Chats[0].Status != app.SyncServerOnly {
		t.Fatalf("list B: %+v %v", list, err)
	}
	if r := b.pull(t, app.PullRequest{}); len(r.Installed) != 1 || len(r.Installed[0].Resume) != 1 {
		t.Fatalf("pull B: %+v", r)
	}
	if !b.has(b.proj) || b.has(a.proj) {
		t.Fatal("las rutas no se reescribieron")
	}
	// Avance rápido: A sigue y B baja la versión nueva.
	a.appendTo(flowID, "sigue A")
	a.push(t, app.PushRequest{})
	if r := b.pull(t, app.PullRequest{}); len(r.Installed) != 1 || !b.has("sigue A") {
		t.Fatalf("avance rápido: %+v", r)
	}
	// Se separan: los dos cambian; B se queda su línea en una rama.
	a.appendTo(flowID, "solo A")
	b.appendTo(flowID, "solo B")
	a.push(t, app.PushRequest{})
	r := b.push(t, app.PushRequest{})
	if len(r.Forked) != 1 || len(r.Pushed) != 1 || r.Pushed[0].ID != r.Forked[0].NewID {
		t.Fatalf("rama al subir: %+v", r)
	}
	if !b.has("solo A") || !b.has("solo B") {
		t.Fatal("B perdió líneas")
	}
	pr := a.pull(t, app.PullRequest{})
	if len(pr.Installed) != 1 || !a.has("solo B") {
		t.Fatalf("A baja la rama: %+v", pr)
	}
	// Se separan al bajar: la rama queda solo aquí hasta el siguiente push.
	a.appendTo(flowID, "A otra vez")
	b.appendTo(flowID, "B otra vez")
	a.push(t, app.PushRequest{})
	if r := b.pull(t, app.PullRequest{}); len(r.Forked) != 1 || !b.has("B otra vez") || !b.has("A otra vez") {
		t.Fatalf("rama al bajar: %+v", r)
	}
	if r := b.push(t, app.PushRequest{All: true}); len(r.Pushed) != 1 {
		t.Fatalf("la rama se sube después: %+v", r)
	}
	// Por id, de otro proyecto, con --cwd.
	c := f.machine("C")
	c.add(t)
	cwd := filepath.Join(c.home, "otra")
	mustDo(t, os.MkdirAll(cwd, 0o755))
	if r := c.pull(t, app.PullRequest{IDs: []string{flowID}, Cwd: cwd}); len(r.Installed) != 1 {
		t.Fatalf("pull por id: %+v", r)
	}
	if r := c.pull(t, app.PullRequest{From: "nadie", All: true}); len(r.Installed) != 0 {
		t.Fatalf("--from: %+v", r)
	}
}

func TestHubFlowOlderHeadAndTamper(t *testing.T) {
	f := newFlow(t)
	a := f.machine("A")
	a.add(t)
	a.chat(flowID, "uno")
	a.push(t, app.PushRequest{})
	a.appendTo(flowID, "dos")
	a.push(t, app.PushRequest{})
	sp := filepath.Join(f.server, ".copysse-hub", "spaces", "personal")
	head, err := os.ReadFile(filepath.Join(sp, "HEAD"))
	mustDo(t, err)
	// HEAD apuntando al índice 1 con su sha: el equipo ya vio el 2.
	old, err := os.ReadFile(filepath.Join(sp, "index", "1.age"))
	mustDo(t, err)
	mustDo(t, os.WriteFile(filepath.Join(sp, "HEAD"), []byte("1 "+sha(old)+"\n"), 0o600))
	_, err = a.graph().Hub.List(context.Background(), app.PullRequest{ProjectDir: a.proj})
	if !errors.Is(err, app.ErrIntegrity) {
		t.Fatalf("HEAD antiguo: %v", err)
	}
	// Un índice que no coincide con el sha de HEAD.
	mustDo(t, os.WriteFile(filepath.Join(sp, "HEAD"), head, 0o600))
	mustDo(t, os.WriteFile(filepath.Join(sp, "index", "2.age"), append(old, 'x'), 0o600))
	if _, err = a.graph().Hub.List(context.Background(), app.PullRequest{ProjectDir: a.proj}); !errors.Is(err, app.ErrIntegrity) {
		t.Fatalf("índice cambiado: %v", err)
	}
	// Un índice cifrado para el espacio pero no escrito con su llave (el
	// servidor conoce el destinatario): el MAC lo rechaza.
	forged := forgeIndex(t, sp)
	mustDo(t, os.WriteFile(filepath.Join(sp, "index", "2.age"), forged, 0o600))
	mustDo(t, os.WriteFile(filepath.Join(sp, "HEAD"), []byte("2 "+sha(forged)+"\n"), 0o600))
	_, err = a.graph().Hub.List(context.Background(), app.PullRequest{ProjectDir: a.proj})
	if !errors.Is(err, app.ErrIntegrity) || !strings.Contains(err.Error(), "llave del espacio") {
		t.Fatalf("índice falsificado: %v", err)
	}
}

// R7: una conversación con una subcarpeta que aquí no vale («x:y», que en
// Windows saldría de la raíz) se salta con un aviso, y pull sigue con las
// demás del proyecto.
func TestHubFlowSkipsBadSubdir(t *testing.T) {
	f := newFlow(t)
	a, b := f.machine("A"), f.machine("B")
	a.add(t)
	b.add(t)
	gitInit(t, a.proj)
	sub := filepath.Join(a.proj, "x:y")
	mustDo(t, os.MkdirAll(sub, 0o755))
	const other = "1b2c3d4e-5f60-4a7b-8c9d-0e1f2a3b4c5d"
	a.chat(flowID, "en la raíz")
	a.chatAt(other, sub, "en x:y")
	if r := a.push(t, app.PushRequest{All: true}); len(r.Pushed) != 2 {
		t.Fatalf("push A: %+v", r)
	}
	r := b.pull(t, app.PullRequest{})
	if len(r.Installed) != 1 || r.Installed[0].ID != flowID || len(r.Skipped) != 1 || r.Skipped[0].Chat.ID != other ||
		!strings.Contains(r.Skipped[0].Reason, `"x:y"`) || !strings.Contains(r.Skipped[0].Reason, "--cwd") {
		t.Fatalf("pull B: %+v", r)
	}
	if !b.has("en la raíz") || b.has("en x:y") {
		t.Fatal("B tenía que instalar solo la de la raíz")
	}
	// En la vista previa también sale, y con su id y --cwd se baja.
	if r := b.pull(t, app.PullRequest{DryRun: true}); len(r.Preview.Skipped) != 1 || len(r.Preview.Chats) != 0 {
		t.Fatalf("dry-run: %+v", r.Preview)
	}
	cwd := filepath.Join(b.proj, "xy")
	mustDo(t, os.MkdirAll(cwd, 0o755))
	if r := b.pull(t, app.PullRequest{IDs: []string{other}, Cwd: cwd}); len(r.Installed) != 1 || len(r.Skipped) != 0 {
		t.Fatalf("por id con --cwd: %+v", r)
	}
}

func gitInit(t *testing.T, dir string) {
	t.Helper()
	cmd := exec.Command("git", "init", "-q", dir)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Skipf("sin git: %v %s", err, out)
	}
}
