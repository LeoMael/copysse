package app

import (
	"context"
	"errors"
	"reflect"
	"runtime"
	"strings"
	"testing"

	"copysse/internal/app/apptest"
	"copysse/internal/domain"
)

// projectTool es un fullTool que importa en una carpeta de proyecto.
type projectTool struct{ *fullTool }

func (projectTool) ImportsIntoProject() {}

// hostBundles añade LocalHost a fakeBundles: home de este equipo y
// enlaces simbólicos simulados (prefijo → destino).
type hostBundles struct {
	*fakeBundles
	home  string
	links map[string]string
}

func (h hostBundles) HostHome() (string, error) { return h.home, nil }

func (h hostBundles) RealPath(p string) (string, error) {
	for from, to := range h.links {
		if rest, ok := cutPathPrefix(p, from); ok {
			return to + rest, nil
		}
	}
	return p, nil
}

// projectEnv: paquete de /home/origen/repo creado en este mismo sistema; en
// este equipo el $HOME es /home/yo.
func projectEnv() (*sessionsEnv, *projectTool) {
	e := importEnv()
	pt := &projectTool{e.tool}
	e.svc.d.Tools = apptest.Source[Tool]{pt}
	e.svc.d.Host = hostBundles{fakeBundles: e.bundles, home: "/home/yo"}
	e.bundles.view.m.Project = domain.Project{Cwd: "/home/origen/repo", Root: "/home/origen/repo"}
	e.bundles.view.m.Source = SourceHost{OS: runtime.GOOS, Hostname: "otro-pc", Home: "/home/origen"}
	e.tool.importPlan.Confirmations = nil
	e.tool.importPlan.Summary = domain.ImportSummary{}
	return e, pt
}

// Sin --cwd, el destino se pregunta ANTES de planificar: si se niega
// (también con --dry-run), el adaptador no llega a ver el paquete.
func TestImportDestAskedBeforePlanning(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("rutas Unix")
	}
	for _, dry := range []bool{false, true} {
		e, _ := projectEnv()
		e.conf.Deny = map[string]bool{domain.ConfirmDestCwd: true}
		_, err := e.svc.ImportSessions(context.Background(), "x", Target{}, ImportRequest{DryRun: dry}, e.cf)
		if !errors.Is(err, ErrCanceled) {
			t.Errorf("dry=%v: err = %v", dry, err)
		}
		if e.tool.gotView != nil || len(e.conf.reviewed) != 0 || len(e.fs.Plans) != 0 {
			t.Errorf("dry=%v: planificó o instaló sin confirmar el destino", dry)
		}
		if got := e.conf.AskedIDs(); !reflect.DeepEqual(got, []string{domain.ConfirmDestCwd}) {
			t.Errorf("dry=%v: preguntas = %v", dry, got)
		}
		if q := e.conf.Asked[0]; !q.Danger || !strings.Contains(q.Text, "/home/yo/repo") || !strings.Contains(q.Text, "otro-pc") {
			t.Errorf("dry=%v: pregunta = %+v", dry, q)
		}
	}
	e, _ := projectEnv()
	res, err := e.svc.ImportSessions(context.Background(), "x", Target{}, ImportRequest{}, e.cf)
	if err != nil {
		t.Fatal(err)
	}
	if got := e.tool.gotImport; got.DestCwd != "/home/yo/repo" || !got.DestFromManifest {
		t.Errorf("el adaptador recibió %+v", got)
	}
	if got := e.conf.AskedIDs(); !reflect.DeepEqual(got, []string{domain.ConfirmDestCwd, domain.ConfirmApply}) {
		t.Errorf("preguntas = %v", got)
	}
	sum := res.Preview.Plan.Summary
	if !sum.DestFromManifest || sum.DestCwd != "/home/yo/repo" || len(e.conf.reviewed) != 1 || !res.Preview.DestConfirmed {
		t.Errorf("resumen = %+v, revisiones = %d, confirmado = %v", sum, len(e.conf.reviewed), res.Preview.DestConfirmed)
	}
}

// Con --cwd no se pregunta el destino y se pasa su ruta física.
func TestImportDestFromFlag(t *testing.T) {
	e, _ := projectEnv()
	e.svc.d.Host = hostBundles{fakeBundles: e.bundles, home: "/home/yo", links: map[string]string{"/home": "/var/home"}}
	if _, err := e.svc.ImportSessions(context.Background(), "x", Target{}, ImportRequest{DestCwd: "/home/yo/aqui"}, e.cf); err != nil {
		t.Fatal(err)
	}
	if got := e.tool.gotImport; got.DestCwd != "/var/home/yo/aqui" || got.DestFromManifest || len(e.conf.reviewed) != 1 ||
		e.conf.reviewed[0].(*ImportPreview).DestConfirmed {
		t.Errorf("el adaptador recibió %+v", got)
	}
	if got := e.conf.AskedIDs(); !reflect.DeepEqual(got, []string{domain.ConfirmApply}) {
		t.Errorf("preguntas = %v", got)
	}
}

// Rutas hostiles del manifiesto: se rechazan antes de preguntar o planificar,
// con el error escapado. Un adaptador sin ProjectImporter no se valida.
func TestImportDestRejectsHostileManifest(t *testing.T) {
	cases := map[string]func(m *Manifest){
		"cwd con ESC":       func(m *Manifest) { m.Project.Cwd = "/home/origen/\x1b[2Jrepo" },
		"cwd con bidi":      func(m *Manifest) { m.Project.Cwd = "/home/origen/\u202erepo" },
		"cwd relativa":      func(m *Manifest) { m.Project.Cwd = "repo" },
		"cwd con ..":        func(m *Manifest) { m.Project.Cwd = "/home/origen/../../etc" },
		"cwd con .":         func(m *Manifest) { m.Project.Cwd = `C:\w\.\p` },
		"cwd vacía":         func(m *Manifest) { m.Project.Cwd = "" },
		"root con salto":    func(m *Manifest) { m.Project.Root = "/home/origen\n/repo" },
		"root relativa":     func(m *Manifest) { m.Project.Root = "./repo" },
		"home relativo":     func(m *Manifest) { m.Source.Home = "origen" },
		"home con C1 (CSI)": func(m *Manifest) { m.Source.Home = "/home/\u009b2J" },
	}
	for name, edit := range cases {
		e, _ := projectEnv()
		edit(&e.bundles.view.m)
		_, err := e.svc.ImportSessions(context.Background(), "x", Target{}, ImportRequest{DestCwd: "/aqui"}, e.cf)
		if err == nil {
			t.Errorf("%s: aceptado", name)
			continue
		}
		if strings.ContainsAny(err.Error(), "\x1b\n\u009b\u202e") {
			t.Errorf("%s: error sin escapar: %q", name, err)
		}
		if e.tool.gotView != nil || len(e.conf.Asked) != 0 {
			t.Errorf("%s: siguió tras rechazar el manifiesto", name)
		}
	}
	e := importEnv() // sin ProjectImporter: ni se valida ni se pregunta
	e.bundles.view.m.Project.Cwd = "relativa"
	if _, err := e.svc.ImportSessions(context.Background(), "x", Target{}, ImportRequest{}, e.cf); err != nil {
		t.Errorf("sin ProjectImporter: %v", err)
	}
}

// Paquete de otro sistema: sin --cwd no se adivina; con --cwd se avisa de
// que la conversación menciona rutas de ese sistema.
func TestImportDestCrossOS(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("prueba desde Unix")
	}
	e, _ := projectEnv()
	m := &e.bundles.view.m
	m.Project = domain.Project{Cwd: `C:\Users\o\repo`, Root: `C:\Users\o\repo`}
	m.Source = SourceHost{OS: "windows", Home: `C:\Users\o`}
	if _, err := e.svc.ImportSessions(context.Background(), "x", Target{}, ImportRequest{}, e.cf); !errors.Is(err, errCrossOSDest) {
		t.Fatalf("sin --cwd: %v", err)
	}
	if e.tool.gotView != nil || len(e.conf.Asked) != 0 {
		t.Error("siguió sin destino")
	}
	res, err := e.svc.ImportSessions(context.Background(), "x", Target{}, ImportRequest{DestCwd: "/home/yo/repo"}, e.cf)
	if err != nil {
		t.Fatal(err)
	}
	if !hasCode(res.Preview.Plan.Warnings, domain.WarnCrossOS) {
		t.Errorf("falta el aviso de otro sistema: %+v", res.Preview.Plan.Warnings)
	}
	// Mismo sistema: sin aviso.
	e, _ = projectEnv()
	res, err = e.svc.ImportSessions(context.Background(), "x", Target{}, ImportRequest{DestCwd: "/home/yo/repo"}, e.cf)
	if err != nil || hasCode(res.Preview.Plan.Warnings, domain.WarnCrossOS) {
		t.Errorf("aviso de otro sistema sin motivo: %v %+v", err, res.Preview.Plan.Warnings)
	}
}

func TestImportDestNeedsLocalHost(t *testing.T) {
	e, _ := projectEnv()
	d := e.svc.d
	d.Host = nil
	if _, err := NewSessions(d); !errors.Is(err, ErrMisconfig) || !strings.Contains(err.Error(), "Host") {
		t.Errorf("err = %v", err)
	}
}

// homeRest traduce también con un $HOME enlazado (Fedora Atomic, macOS) y
// con paquetes antiguos que guardaban el $HOME sin resolver.
func TestHomeRest(t *testing.T) {
	cases := []struct {
		cwd, home, rest string
		ok              bool
	}{
		{"/home/u/repo", "/home/u", "/repo", true},
		{"/home/u/repo", "/home/u/", "/repo", true},
		{"/home/u", "/home/u", "", true},
		{"/var/home/u/repo", "/var/home/u", "/repo", true},
		{"/var/home/u/repo", "/home/u", "/repo", true}, // paquete antiguo: $HOME sin resolver
		{"/home/u/repo", "/var/home/u", "/repo", true}, // cwd sin resolver
		{"/home/uu/repo", "/home/u", "", false},
		{"/srv/repo", "/home/u", "", false},
		{"/a/b/home/u/repo", "/home/u", "", false}, // solo un tramo de más
		{`C:\Users\o\repo`, `C:\Users\o`, `\repo`, true},
		{"/home/u/repo", "/", "", false},
	}
	for _, c := range cases {
		rest, ok := homeRest(c.cwd, c.home)
		if rest != c.rest || ok != c.ok {
			t.Errorf("homeRest(%q, %q) = %q, %v; quiero %q, %v", c.cwd, c.home, rest, ok, c.rest, c.ok)
		}
	}
}

// Paquete de un $HOME enlazado: se traduce al $HOME de aquí.
func TestImportDestSymlinkedSourceHome(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("rutas Unix")
	}
	e, _ := projectEnv()
	e.bundles.view.m.Project = domain.Project{Cwd: "/var/home/origen/repo", Root: "/var/home/origen/repo"}
	if _, err := e.svc.ImportSessions(context.Background(), "x", Target{}, ImportRequest{}, e.cf); err != nil {
		t.Fatal(err)
	}
	if got := e.tool.gotImport.DestCwd; got != "/home/yo/repo" {
		t.Errorf("DestCwd = %q", got)
	}
}

// Exportar: lo pedido que el plan no incluye se avisa (salvo que el
// adaptador ya lo explique).
func TestExportWarnsNotIncluded(t *testing.T) {
	e := newSessionsEnv()
	e.tool.exportPlan = exportPlan()
	req := ExportRequest{IDs: []string{"s1"}, WithMemory: true, WithCheckpoints: true}
	res, err := e.svc.ExportSessions(context.Background(), Target{Tool: domain.ToolClaude}, req, e.cf)
	if err != nil {
		t.Fatal(err)
	}
	if n := countCode(res.Preview.Plan.Warnings, domain.WarnNotIncluded); n != 2 {
		t.Errorf("avisos = %+v", res.Preview.Plan.Warnings)
	}
	e = newSessionsEnv()
	e.tool.exportPlan = exportPlan()
	e.tool.exportPlan.WithCheckpoints = true
	e.tool.exportPlan.Warnings = append(e.tool.exportPlan.Warnings, domain.Warning{Code: domain.WarnGeneric,
		Text: "pediste --with-memory pero este proyecto no tiene memoria"})
	res, err = e.svc.ExportSessions(context.Background(), Target{Tool: domain.ToolClaude}, req, e.cf)
	if err != nil {
		t.Fatal(err)
	}
	if n := countCode(res.Preview.Plan.Warnings, domain.WarnNotIncluded); n != 0 {
		t.Errorf("aviso repetido: %+v", res.Preview.Plan.Warnings)
	}
}

func hasCode(ws []domain.Warning, code string) bool { return countCode(ws, code) > 0 }

func countCode(ws []domain.Warning, code string) int {
	n := 0
	for _, w := range ws {
		if w.Code == code {
			n++
		}
	}
	return n
}

// Un paquete sin el $HOME de origen (de otra persona o de un grupo) se
// traduce igual si su carpeta está en una carpeta personal habitual.
func TestImportDestWithoutSourceHome(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("rutas Unix")
	}
	for cwd, want := range map[string]string{"/home/origen/repo": "/home/yo/repo", "/var/home/origen/a/b": "/home/yo/a/b",
		"/Users/o/r": "/home/yo/r", "/root/r": "/home/yo/r", "/srv/repo": "/srv/repo", "/home": "/home"} {
		e, _ := projectEnv()
		e.bundles.view.m.Project = domain.Project{Cwd: cwd, Root: cwd}
		e.bundles.view.m.Source = SourceHost{OS: runtime.GOOS}
		if _, err := e.svc.ImportSessions(context.Background(), "x", Target{}, ImportRequest{}, e.cf); err != nil {
			t.Fatal(err)
		}
		if got := e.tool.gotImport.DestCwd; got != want {
			t.Errorf("%s: %s, quiero %s", cwd, got, want)
		}
		if q := e.conf.Asked[0]; !strings.Contains(q.Text, "otro equipo") {
			t.Errorf("pregunta: %s", q.Text)
		}
	}
	if got := usualHome(`C:\Users\o\repo`); got != `C:\Users\o` {
		t.Error(got)
	}
}
