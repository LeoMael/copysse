package main

import (
	"fmt"
	"go/ast"
	"path"
	"strconv"
	"strings"
)

// domainIO: paquetes de la biblioteca estándar con E/S, vetados en domain.
var domainIO = map[string]bool{
	"os":            true,
	"os/exec":       true,
	"io/fs":         true,
	"io/ioutil":     true,
	"net":           true,
	"path/filepath": true,
	"syscall":       true,
}

// cmdForbidden: llamadas de E/S que no pueden aparecer en cmd/copysse.
var cmdForbidden = map[string]func(string) bool{
	"os": func(n string) bool {
		return n == "WriteFile" || n == "Rename" || n == "OpenFile" || strings.HasPrefix(n, "Remove")
	},
	"os/exec": func(n string) bool { return strings.HasPrefix(n, "Command") },
}

// checkImports aplica la tabla de imports prohibidos de ARQUITECTURA.md §4
// (solo archivos sin _test, que son los que analiza archcheck):
//
//	origen                                   no puede importar
//	internal/**                              cmd/**
//	internal/** salvo internal/ui/**         internal/ui/**
//	internal/app/**                          internal/tools/* concretos
//	internal/app/**, internal/present/**,    internal/infra/fsx/** (el ejecutor:
//	internal/tools/**                        usan el vocabulario internal/fsplan)
//	internal/domain/**                       internal/* salvo domain; E/S de la
//	                                         biblioteca estándar (domainIO, net/*)
//	internal/fsplan/**                       nada salvo fsplanStd
//
// infra/fsx solo lo importan infra (installer, secretwrite, secret…),
// compose y las pruebas del ejecutor.
func checkImports(p *project) []Violation {
	var out []Violation
	for _, src := range p.files {
		for _, spec := range src.file.Imports {
			imp, err := strconv.Unquote(spec.Path.Value)
			if err != nil {
				continue
			}
			if why := forbiddenImport(src.dir, imp, p.module); why != "" {
				out = append(out, newViolation(ruleImport, src.rel, p.line(spec.Pos()), 0, 0, why))
			}
		}
	}
	return out
}

// forbiddenImport devuelve el motivo si dir no puede importar imp, o "".
func forbiddenImport(dir, imp, module string) string {
	if !underDir(dir, "internal") {
		return ""
	}
	target, internal := modRel(imp, module)
	if !internal {
		return externalRule(dir, imp, target)
	}
	if underDir(target, "cmd") {
		return "internal importa cmd: " + imp
	}
	if underDir(target, "internal/ui") && !underDir(dir, "internal/ui") {
		return "internal importa la TUI: " + imp
	}
	if underDir(dir, "internal/app") && strings.HasPrefix(target, "internal/tools/") {
		return "app importa el adaptador concreto " + imp + " (solo puertos)"
	}
	if why := executorRule(dir, imp, target); why != "" {
		return why
	}
	if underDir(dir, "internal/domain") {
		return domainRule(imp, target, internal)
	}
	if underDir(dir, "internal/fsplan") {
		return "fsplan importa un paquete interno: " + imp
	}
	return ""
}

// executorUsers: paquetes que describen planes con internal/fsplan y no
// pueden depender del ejecutor transaccional infra/fsx.
var executorUsers = []string{"internal/app", "internal/present", "internal/tools"}

func executorRule(dir, imp, target string) string {
	if !underDir(target, "internal/infra/fsx") {
		return ""
	}
	for _, d := range executorUsers {
		if underDir(dir, d) {
			return d + " importa el ejecutor " + imp + " (usa internal/fsplan; ejecuta un app.Installer)"
		}
	}
	return ""
}

// fsplanStd: lo único que puede importar internal/fsplan (vocabulario puro,
// sin E/S).
var fsplanStd = map[string]bool{
	"context": true,
	"errors":  true,
	"io":      true,
	"io/fs":   true,
	"time":    true,
}

// externalRule aplica las reglas a un import de fuera del módulo.
func externalRule(dir, imp, target string) string {
	if underDir(dir, "internal/domain") {
		return domainRule(imp, target, false)
	}
	if underDir(dir, "internal/fsplan") && !fsplanStd[imp] {
		return "fsplan importa algo más que tipos de la biblioteca estándar: " + imp
	}
	return ""
}

func domainRule(imp, target string, internal bool) string {
	if internal && !underDir(target, "internal/domain") {
		return "domain importa un paquete interno: " + imp
	}
	if !internal && (domainIO[imp] || strings.HasPrefix(imp, "net/")) {
		return "domain importa E/S: " + imp
	}
	return ""
}

// modRel devuelve la ruta relativa al módulo y si imp pertenece a él.
func modRel(imp, module string) (string, bool) {
	if module == "" {
		return imp, false
	}
	if imp == module {
		return ".", true
	}
	if strings.HasPrefix(imp, module+"/") {
		return strings.TrimPrefix(imp, module+"/"), true
	}
	return imp, false
}

// checkCmdCalls señala E/S directa en cmd/copysse (debe ir por app/infra).
func checkCmdCalls(p *project) []Violation {
	var out []Violation
	for _, src := range p.files {
		if !underDir(src.dir, "cmd/copysse") {
			continue
		}
		names := localImports(src.file)
		ast.Inspect(src.file, func(n ast.Node) bool {
			if v, ok := cmdCall(p, src, names, n); ok {
				out = append(out, v)
			}
			return true
		})
	}
	return out
}

// localImports asocia el nombre local (alias incluido) con os y os/exec.
func localImports(f *ast.File) map[string]string {
	names := map[string]string{}
	for _, spec := range f.Imports {
		imp, err := strconv.Unquote(spec.Path.Value)
		if err != nil || cmdForbidden[imp] == nil {
			continue
		}
		name := path.Base(imp)
		if spec.Name != nil {
			name = spec.Name.Name
		}
		names[name] = imp
	}
	return names
}

func cmdCall(p *project, src source, names map[string]string, n ast.Node) (Violation, bool) {
	sel, ok := n.(*ast.SelectorExpr)
	if !ok {
		return Violation{}, false
	}
	x, ok := sel.X.(*ast.Ident)
	if !ok {
		return Violation{}, false
	}
	imp, ok := names[x.Name]
	if !ok || !cmdForbidden[imp](sel.Sel.Name) {
		return Violation{}, false
	}
	detail := fmt.Sprintf("%s.%s en cmd (debe ir por app/infra)", path.Base(imp), sel.Sel.Name)
	return newViolation(ruleCmdIO, src.rel, p.line(sel.Pos()), 0, 0, detail), true
}
