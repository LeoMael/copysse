package launcher

import (
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"

	"copysse/internal/domain"
	"copysse/internal/infra/text"
)

// Códigos de salida del lanzador cuando no llega a ejecutar la herramienta.
const (
	exitNotFound = 127 // no hay lanzador o herramienta
	exitCannot   = 126 // no se pudo ejecutar
)

// Main es la entrada multi-call de copysse: si el ejecutable se llama como
// un lanzador (claude2, claude2.exe) o se pide `copysse launch CMD -- ARGS`,
// abre la herramienta y devuelve su código (handled = true). Si es la CLI
// normal, devuelve handled = false sin hacer nada.
func Main(args []string) (code int, handled bool) {
	if len(args) == 0 {
		return 0, false
	}
	name := CommandName(args[0])
	if !isCopysse(name) {
		return Runner{}.Run(name, args[1:]), true
	}
	if len(args) < 2 || args[1] != "launch" {
		return 0, false
	}
	cmd, rest, err := parseLaunch(args[2:])
	if err != nil {
		fmt.Fprintln(os.Stderr, "copysse launch:", err)
		return 2, true
	}
	return Runner{}.Run(cmd, rest), true
}

// CommandName es el nombre con el que se llamó al ejecutable, sin carpeta
// ni .exe.
func CommandName(argv0 string) string {
	base := filepath.Base(strings.ReplaceAll(argv0, `\`, "/"))
	if strings.HasSuffix(strings.ToLower(base), ".exe") {
		base = base[:len(base)-len(".exe")]
	}
	return base
}

// isCopysse dice si name es la propia CLI (copysse, copysse-linux-amd64,
// copysse.test…) y no un lanzador.
func isCopysse(name string) bool {
	n := strings.ToLower(name)
	if n == "copysse" {
		return true
	}
	for _, sep := range []string{"-", ".", "_"} {
		if strings.HasPrefix(n, "copysse"+sep) {
			return true
		}
	}
	return false
}

// parseLaunch lee `CMD -- ARGS…` (el -- es obligatorio: así ningún argumento
// de la herramienta se confunde con uno de copysse).
func parseLaunch(args []string) (string, []string, error) {
	if len(args) < 2 || args[1] != "--" {
		return "", nil, errors.New("uso: copysse launch COMANDO -- [ARGUMENTOS…]")
	}
	if err := domain.ValidCommandName(args[0]); err != nil {
		return "", nil, err
	}
	return args[0], args[2:], nil
}

// Runner abre la herramienta de un lanzador. El valor cero usa el sistema.
type Runner struct {
	Manifest string                                   // "" = sys.ConfigDir()/launchers.json
	Self     func() (string, error)                   // nil = os.Executable
	Environ  func() []string                          // nil = os.Environ
	Getenv   func(string) string                      // nil = os.Getenv (PATH)
	Exec     func(bin string, argv, env []string) int // nil = execTool (syscall.Exec en Unix)
	Stderr   io.Writer                                // nil = os.Stderr
	GOOS     string                                   // "" = runtime.GOOS
}

// Run abre la herramienta del lanzador cmd con args y devuelve su código de
// salida (en Unix no vuelve si la ejecuta).
func (r Runner) Run(cmd string, args []string) int {
	e, m, err := r.entry(cmd)
	if err != nil {
		r.fail("%v", err)
		return exitNotFound
	}
	bin, err := r.resolve(e.Tool, m)
	if err != nil {
		r.fail("%v", err)
		return exitNotFound
	}
	env, err := r.env(e)
	if err != nil {
		r.fail("%v", err)
		return exitCannot
	}
	run := r.Exec
	if run == nil {
		run = execTool
	}
	argv := append([]string{bin}, e.Launch.Args...)
	return run(bin, append(argv, args...), env)
}

// entry busca el lanzador cmd en launchers.json.
func (r Runner) entry(cmd string) (Entry, *Manifest, error) {
	mp, err := manifestPath(r.Manifest)
	if err != nil {
		return Entry{}, nil, err
	}
	m, _, err := readManifest(mp)
	if err != nil {
		return Entry{}, nil, err
	}
	e, ok := m.find(cmd)
	if !ok || e.Removed {
		return Entry{}, nil, fmt.Errorf("`%s` no es (o ya no es) un comando de copysse: ejecuta `copysse shell-init` "+
			"para regenerar los comandos de las cuentas", cmd)
	}
	if err := domain.ValidCommandName(e.Tool); err != nil {
		return Entry{}, nil, fmt.Errorf("%s: herramienta no válida en launchers.json", cmd)
	}
	return e, m, nil
}

func (r Runner) fail(format string, a ...any) {
	w := r.Stderr
	if w == nil {
		w = os.Stderr
	}
	fmt.Fprintln(w, "copysse:", text.Sanitize(fmt.Sprintf(format, a...)))
}

func (r Runner) goos() string {
	if r.GOOS != "" {
		return r.GOOS
	}
	return runtime.GOOS
}

// env es el entorno de la herramienta: el heredado con la carpeta de la
// cuenta y, si la herramienta usa token, el que copysse guarda leído ahora
// (sin archivo o vacío, se quita el heredado: sería el de otra cuenta).
func (r Runner) env(e Entry) ([]string, error) {
	environ := os.Environ
	if r.Environ != nil {
		environ = r.Environ
	}
	fold := r.goos() == "windows"
	env, err := applyLaunchEnv(environ(), e, fold)
	if err != nil {
		return nil, err
	}
	if e.EnvVar != "" && e.Home != "" {
		env = setEnv(env, e.EnvVar, e.Home, fold)
	}
	if e.TokenVar == "" {
		return env, nil
	}
	tok := ""
	if e.TokenFile != "" {
		b, err := os.ReadFile(e.TokenFile)
		if err != nil && !errors.Is(err, os.ErrNotExist) {
			return nil, fmt.Errorf("leer el token de %s: %w", e.Command, err)
		}
		tok = strings.TrimSpace(string(b))
	}
	if tok == "" {
		return unsetEnv(env, e.TokenVar, fold), nil
	}
	return setEnv(env, e.TokenVar, tok, fold), nil
}

func applyLaunchEnv(env []string, e Entry, fold bool) ([]string, error) {
	for _, k := range e.Launch.Unset {
		env = unsetEnv(env, k, fold)
	}
	for _, kv := range e.Launch.Env {
		k, v, ok := strings.Cut(kv, "=")
		if !ok || k == "" {
			return nil, errors.New("entorno del lanzador no válido")
		}
		env = setEnv(env, k, v, fold)
	}
	return env, nil
}

// setEnv fija k=v quitando las anteriores (sin distinguir mayúsculas en Windows).
func setEnv(env []string, k, v string, fold bool) []string {
	return append(unsetEnv(env, k, fold), k+"="+v)
}

func unsetEnv(env []string, k string, fold bool) []string {
	out := env[:0:0]
	for _, kv := range env {
		name, _, _ := strings.Cut(kv, "=")
		if name == k || (fold && strings.EqualFold(name, k)) {
			continue
		}
		out = append(out, kv)
	}
	return out
}

// windowsExts son las extensiones que Windows sabe ejecutar directamente
// (las mismas que filtra la función de PowerShell).
var windowsExts = []string{".exe", ".cmd", ".bat", ".com"}

// resolve busca la herramienta en el PATH, en orden, y se salta lo que es
// de copysse: el propio ejecutable (un lanzador es un enlace a copysse) y
// cualquier lanzador. No se salta la carpeta de comandos entera, porque el
// instalador nativo de Claude Code pone `claude` justo ahí (~/.local/bin).
func (r Runner) resolve(tool string, m *Manifest) (string, error) {
	getenv := os.Getenv
	if r.Getenv != nil {
		getenv = r.Getenv
	}
	self := r.self()
	for _, dir := range filepath.SplitList(getenv("PATH")) {
		if dir == "" || !filepath.IsAbs(dir) {
			continue
		}
		cand, err := exec.LookPath(filepath.Join(dir, tool))
		if err != nil || !r.runnable(cand) {
			continue
		}
		if (self != "" && sameFile(cand, self)) || isOwnLauncher(cand, m, r.goos()) {
			continue
		}
		return cand, nil
	}
	return "", fmt.Errorf("no encontré `%s` en el PATH (instala la herramienta o revisa el PATH)", tool)
}

func (r Runner) self() string {
	get := os.Executable
	if r.Self != nil {
		get = r.Self
	}
	s, err := get()
	if err != nil {
		return ""
	}
	return s
}

// runnable: en Windows, solo las extensiones que se pueden lanzar.
func (r Runner) runnable(path string) bool {
	if r.goos() != "windows" {
		return true
	}
	ext := strings.ToLower(filepath.Ext(path))
	for _, x := range windowsExts {
		if ext == x {
			return true
		}
	}
	return false
}

// isOwnLauncher dice si path es un lanzador de copysse (script con la marca
// o un archivo del manifiesto).
func isOwnLauncher(path string, m *Manifest, goos string) bool {
	if goos != "windows" && hasMarker(path) {
		return true
	}
	if m == nil {
		return false
	}
	for _, e := range m.Launchers {
		if sameFile(e.Path, path) {
			return true
		}
	}
	return false
}
