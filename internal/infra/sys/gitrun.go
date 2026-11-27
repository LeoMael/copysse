package sys

import (
	"context"
	"fmt"
	"os"
	"runtime"
	"strconv"
	"strings"
)

// Git se ejecuta en carpetas que pueden venir de un paquete o de un repo
// ajeno, así que su configuración local (.git/config, .git/info/attributes)
// no es de fiar: core.fsmonitor, los hooks y los filtros clean/smudge/process
// ejecutan órdenes arbitrarias aunque solo se pida `git status`. Toda llamada
// pasa por gitRunner (sobre Runner), que:
//   - fija desde la línea de órdenes (que manda sobre .git/config) fsmonitor,
//     hooks y caché de no seguidos, y exige bare repos explícitos;
//   - no toma bloqueos opcionales (no reescribe el índice), sin paginador ni
//     preguntas por terminal;
//   - anula los comandos de todos los filtros definidos en la configuración
//     (con GIT_CONFIG_COUNT, que no tiene problemas de citado con nombres
//     raros), porque un filtro se ejecuta al comparar archivos "racy";
//   - toma las rutas tal cual (GIT_LITERAL_PATHSPECS=1): un archivo que se
//     llame «:!llave.pem» o «:(glob)*» es ese archivo, no un pathspec
//     mágico. Quien necesite pathspecs (check-ignore no admite «literal»)
//     lo anula en su llamada con GIT_LITERAL_PATHSPECS=0.

// gitHardening son las opciones globales que van antes de cada subcomando.
func gitHardening() []string {
	hooks := "/dev/null"
	if runtime.GOOS == "windows" {
		hooks = "NUL"
	}
	return []string{
		"-c", "core.fsmonitor=false",
		"-c", "core.hooksPath=" + hooks,
		"-c", "core.untrackedCache=false",
		"-c", "safe.bareRepository=explicit",
		"--no-pager", "--no-optional-locks",
	}
}

// gitEnv es el entorno de git: el del proceso más los ajustes fijos y las
// anulaciones de configuración (clave, valor).
func gitEnv(overrides [][2]string) []string {
	env := []string{}
	for _, kv := range os.Environ() {
		if !inheritedGitVar(kv) {
			env = append(env, kv)
		}
	}
	env = append(env, "GIT_OPTIONAL_LOCKS=0", "GIT_TERMINAL_PROMPT=0", "GIT_PAGER=cat", "PAGER=cat",
		"GIT_LITERAL_PATHSPECS=1")
	if len(overrides) > 0 {
		env = append(env, "GIT_CONFIG_COUNT="+strconv.Itoa(len(overrides)))
		for n, o := range overrides {
			env = append(env, "GIT_CONFIG_KEY_"+strconv.Itoa(n)+"="+o[0], "GIT_CONFIG_VALUE_"+strconv.Itoa(n)+"="+o[1])
		}
	}
	return env
}

// inheritedGitVar: una variable del entorno heredado que cambiaría las
// protecciones (anulaciones de configuración y la forma de leer las rutas;
// GIT_GLOB_PATHSPECS y compañía chocan con GIT_LITERAL_PATHSPECS).
func inheritedGitVar(kv string) bool {
	for _, p := range []string{"GIT_CONFIG_COUNT=", "GIT_CONFIG_KEY_", "GIT_CONFIG_VALUE_", "GIT_LITERAL_PATHSPECS=",
		"GIT_GLOB_PATHSPECS=", "GIT_NOGLOB_PATHSPECS=", "GIT_ICASE_PATHSPECS="} {
		if strings.HasPrefix(kv, p) {
			return true
		}
	}
	return false
}

// gitRunner ejecuta git en dir con las protecciones de arriba.
type gitRunner struct {
	ctx       context.Context
	dir       string
	overrides [][2]string
}

// newGitRunner prepara un runner para dir: lee (sin ejecutar nada) qué
// filtros define la configuración y los anula.
func newGitRunner(ctx context.Context, dir string) gitRunner {
	g := gitRunner{ctx: ctx, dir: dir}
	g.overrides = filterOverrides(g.raw("config", "-z", "--name-only", "--get-regexp", `^filter\.`))
	return g
}

// raw ejecuta git y devuelve la salida sin recortar ("" si falla).
func (g gitRunner) raw(args ...string) string {
	out, err := g.output(args...)
	if err != nil {
		return ""
	}
	return out
}

// output ejecuta git con Runner (entorno de gitEnv); un código de salida
// distinto de 0 es un error.
func (g gitRunner) output(args ...string) (string, error) {
	full := append(gitHardening(), "-C", g.dir)
	r := Runner{Environ: func() []string { return gitEnv(g.overrides) }}
	out, err := r.Run(g.ctx, Cmd{Bin: "git", Args: append(full, args...)})
	if err == nil && out.ExitCode != 0 {
		err = fmt.Errorf("git terminó con código %d", out.ExitCode)
	}
	return string(out.Stdout), err
}

// run ejecuta git y devuelve la salida sin espacios a los lados.
func (g gitRunner) run(args ...string) (string, error) {
	out, err := g.output(args...)
	return strings.TrimSpace(out), err
}

// filterOverrides convierte la salida de `git config -z --name-only
// --get-regexp ^filter\.` (claves filter.<nombre>.<clave> separadas por NUL)
// en anulaciones que dejan vacíos los comandos de cada filtro y quitan
// "required" (un filtro obligatorio sin comando haría fallar a git).
func filterOverrides(out string) [][2]string {
	seen := map[string]bool{}
	var res [][2]string
	for _, key := range strings.Split(out, "\x00") {
		key = strings.TrimSpace(key)
		dot := strings.LastIndexByte(key, '.')
		if !strings.HasPrefix(key, "filter.") || dot <= len("filter.") {
			continue
		}
		name := key[len("filter."):dot]
		if seen[name] {
			continue
		}
		seen[name] = true
		for _, k := range []string{"clean", "smudge", "process"} {
			res = append(res, [2]string{"filter." + name + "." + k, ""})
		}
		res = append(res, [2]string{"filter." + name + ".required", "false"})
	}
	return res
}

// isDirty indica si hay cambios en archivos seguidos. Fidelidad reducida a
// propósito: no mira archivos no seguidos (--untracked-files=no) ni
// submódulos, para no recorrer árboles ajenos ni entrar en otros repos.
func (g gitRunner) isDirty() bool {
	st, err := g.run("status", "--porcelain", "--untracked-files=no", "--ignore-submodules=all")
	return err == nil && st != ""
}
