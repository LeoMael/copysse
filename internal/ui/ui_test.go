package ui

import (
	"context"
	"os"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"copysse/internal/app"
	"copysse/internal/app/apptest"
	"copysse/internal/domain"
	"copysse/internal/present"
)

const (
	id1     = "11111111-2222-3333-4444-555555555555"
	id2     = "66666666-7777-8888-9999-000000000000"
	project = "/home/u/proj"
)

// fixture son los casos de uso reales de app sobre herramientas en memoria.
type fixture struct {
	claude      *fullTool
	opencode    *credTool
	agy         *bareTool
	repo        *apptest.Repo
	bundles     *fakeBundles
	inst        *apptest.Installer
	failInstall bool
	deps        Deps
}

func newFixture(t *testing.T) *fixture {
	t.Helper()
	f := &fixture{claude: newFullTool(domain.ToolClaude), agy: newBareTool(domain.ToolAgy), repo: &apptest.Repo{}}
	f.opencode = &credTool{fullTool: newFullTool(domain.ToolOpenCode), creds: []domain.Credential{
		{Provider: "anthropic", ID: "a1", Label: "yo@example.com", Method: "oauth", Active: true},
		{Provider: "openai", ID: "o1", Label: "trabajo", Method: "api key"},
	}}
	f.bundles = &fakeBundles{base: t.TempDir(), stored: map[string]app.Manifest{}}
	f.inst = &apptest.Installer{OnApply: installInto(f.claude.bareTool, &f.failInstall)}
	f.repo.Accs = append(f.repo.Accs, domain.Account{Tool: domain.ToolClaude, Name: "dos",
		Home: "/home/u/.claude-dos", Command: "claude-dos", AuthMode: domain.AuthToken})
	src := apptest.Source[app.Tool]{f.claude, f.opencode, f.agy}
	accs, err := app.NewAccountResolver(src, f.repo)
	must(t, err)
	sessions, err := app.NewSessions(app.SessionsDeps{Tools: src, Accounts: accs, Bundles: f.bundles, Output: noOutput{},
		Host: apptest.Host{}, FS: f.inst, Clock: apptest.Clock})
	must(t, err)
	auth, err := app.NewAuth(app.AuthDeps{Tools: src, Accounts: accs, Vault: &apptest.Vault{}, Transport: noTrans{},
		Modes: noModes{}, Tokens: &apptest.Tokens{}, TokenPaths: noPaths{}, Files: noFiles{}})
	must(t, err)
	creds, err := app.NewCredentials(src, accs)
	must(t, err)
	f.deps = Deps{
		Tools:       src,
		Accounts:    accs,
		Sessions:    sessions,
		Credentials: creds,
		Auth:        auth,
		Doctor: func(context.Context) present.Lines {
			return present.Lines{present.Check(present.KindOK, "claude 2.1.0"),
				present.Check(present.KindWarn, "aviso \x1b[31mrojo"), present.Check(present.KindError, "falta algo")}
		},
	}
	return f
}

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func (f *fixture) session(tool *bareTool, acc, id, title string) {
	tool.add(acc, domain.Session{ID: id, Title: title, FirstPrompt: "hola mundo", Cwd: project,
		Versions: []string{"2.1.0"}, Size: 2048, ModTime: apptest.T0})
}

func newModelT(t *testing.T, f *fixture, o Options) *Model {
	t.Helper()
	if o.Project == "" {
		o.Project = project
	}
	m, err := newModel(context.Background(), f.deps, o)
	if err != nil {
		t.Fatal(err)
	}
	m.noAnim = true
	m.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
	t.Cleanup(m.shutdown)
	return m
}

// run ejecuta los comandos como lo haría Bubble Tea, en orden y en esta
// goroutine (las operaciones de la app corren en la suya; next espera sus
// eventos). Devuelve true si alguno pidió salir.
func run(t *testing.T, m *Model, cmd tea.Cmd) bool {
	t.Helper()
	quit := false
	queue := []tea.Cmd{cmd}
	for n := 0; len(queue) > 0; n++ {
		if n > 1000 {
			t.Fatal("demasiados comandos")
		}
		c := queue[0]
		queue = queue[1:]
		if c == nil {
			continue
		}
		switch msg := c().(type) {
		case nil:
		case tea.BatchMsg:
			queue = append(queue, msg...)
		case tea.QuitMsg:
			quit = true
		default:
			_, next := m.Update(msg)
			queue = append(queue, next)
		}
	}
	return quit
}

func keyMsg(k string) tea.KeyPressMsg {
	switch k {
	case "enter":
		return tea.KeyPressMsg{Code: tea.KeyEnter}
	case "esc":
		return tea.KeyPressMsg{Code: tea.KeyEscape}
	case "ctrl+c":
		return tea.KeyPressMsg{Code: 'c', Mod: tea.ModCtrl}
	case "up":
		return tea.KeyPressMsg{Code: tea.KeyUp}
	case "down":
		return tea.KeyPressMsg{Code: tea.KeyDown}
	case "tab":
		return tea.KeyPressMsg{Code: tea.KeyTab}
	case " ":
		return tea.KeyPressMsg{Code: tea.KeySpace, Text: " "}
	}
	r := []rune(k)
	return tea.KeyPressMsg{Code: r[0], Text: k}
}

// press envía teclas y ejecuta lo que devuelvan. Devuelve true si se salió.
func press(t *testing.T, m *Model, keys ...string) bool {
	t.Helper()
	quit := false
	for _, k := range keys {
		_, cmd := m.Update(keyMsg(k))
		if run(t, m, cmd) {
			quit = true
		}
	}
	return quit
}

// view dibuja y comprueba el tamaño exacto y, con NO_COLOR, que no haya
// secuencias de escape. Devuelve el texto sin estilos para comparar.
func view(t *testing.T, m *Model) string {
	t.Helper()
	tv := m.View()
	if !tv.AltScreen {
		t.Error("la vista debería pedir la pantalla alternativa")
	}
	v := tv.Content
	lines := strings.Split(v, "\n")
	if len(lines) != m.h {
		t.Errorf("la vista tiene %d líneas, esperaba %d", len(lines), m.h)
	}
	for i, l := range lines {
		if w := lipgloss.Width(l); w > m.w {
			t.Errorf("línea %d mide %d > %d: %q", i, w, m.w, l)
		}
	}
	if strings.ContainsRune(v, 0x1b) && os.Getenv("NO_COLOR") != "" {
		t.Errorf("hay secuencias de escape con NO_COLOR")
	}
	return ansi.Strip(v)
}

// scrollAll junta todo el contenido desplazable de un asistente.
func scrollAll(t *testing.T, m *Model, scroll *int) string {
	t.Helper()
	var b strings.Builder
	for i := 0; i < 40; i++ {
		*scroll = i * (m.bodyHeight() - 4)
		b.WriteString(view(t, m))
	}
	*scroll = 0
	return b.String()
}
