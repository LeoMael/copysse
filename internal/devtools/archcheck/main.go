// Command archcheck comprueba las reglas medibles de docs/ARQUITECTURA.md §4:
// longitud de funciones y archivos, complejidad ciclomática, imports
// prohibidos (tabla en checkImports, imports.go), E/S directa en cmd/copysse,
// ganchos de las pruebas (…ForTests) fuera de los _test.go, duplicación entre
// paquetes y rutas de todo el módulo que chocan en sistemas que no distinguen
// mayúsculas.
//
//	go run ./internal/devtools/archcheck [-strict] [-json] [-allow archivo] [rutas]
//
// Sin -strict solo informa (sale con 0); con -strict sale con 1 si hay
// violaciones. Los errores de uso o de análisis salen con 2.
package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
)

const defaultAllow = "internal/devtools/archcheck/allow.txt"

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

type options struct {
	paths []string
	allow string
}

func run(args []string, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("archcheck", flag.ContinueOnError)
	flags.SetOutput(stderr)
	strict := flags.Bool("strict", false, "sale con 1 si hay violaciones")
	asJSON := flags.Bool("json", false, "salida JSON")
	allow := flags.String("allow", "", "allowlist (por defecto "+defaultAllow+" en la raíz del módulo)")
	if err := flags.Parse(args); err != nil {
		return 2
	}
	r, err := analyze(options{paths: flags.Args(), allow: *allow})
	if err == nil {
		err = write(stdout, r, *asJSON)
	}
	if err != nil {
		fmt.Fprintln(stderr, "archcheck:", err)
		return 2
	}
	for _, u := range r.UnusedAllow {
		fmt.Fprintln(stderr, "archcheck: excepción sin uso en allowlist,", u)
	}
	if *strict && len(r.Violations) > 0 {
		return 1
	}
	return 0
}

func write(w io.Writer, r *result, asJSON bool) error {
	if asJSON {
		return writeJSON(w, r)
	}
	return writeHuman(w, r)
}

func analyze(opt options) (*result, error) {
	paths := opt.paths
	if len(paths) == 0 {
		paths = []string{"."}
	}
	root, module, err := findModule(cleanArg(paths[0]))
	if err != nil {
		return nil, err
	}
	p, err := loadProject(root, module, paths)
	if err != nil {
		return nil, err
	}
	allowPath := opt.allow
	if allowPath == "" {
		allowPath = filepath.Join(root, filepath.FromSlash(defaultAllow))
	}
	entries, err := loadAllow(allowPath, opt.allow != "")
	if err != nil {
		return nil, err
	}
	found, err := runChecks(p)
	if err != nil {
		return nil, err
	}
	kept, allowed := applyAllow(found, entries)
	return newResult(kept, len(p.files), allowed, unusedAllow(entries)), nil
}

func runChecks(p *project) ([]Violation, error) {
	checks := []func(*project) []Violation{checkMetrics, checkImports, checkCmdCalls, checkTestHooks, checkDuplication}
	out, err := checkCaseClash(p)
	if err != nil {
		return nil, err
	}
	for _, check := range checks {
		out = append(out, check(p)...)
	}
	return out, nil
}
