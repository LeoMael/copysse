package main

import (
	"bytes"
	"context"
	"regexp"
	"strings"
	"testing"
)

// extSection es el trozo de extSynopsis de una acción de ext: desde su línea
// «copysse ext ACCIÓN» hasta la de la siguiente.
func extSection(t *testing.T, synopsis, action string) string {
	t.Helper()
	_, rest, ok := strings.Cut(synopsis, "copysse ext "+action+" ")
	if !ok {
		t.Fatalf("la ayuda de ext no describe %q", action)
	}
	if i := strings.Index(rest, "copysse ext "); i >= 0 {
		rest = rest[:i]
	}
	return rest
}

// flagNames son las opciones que declara una acción de ext, tal como las
// imprime el paquete flag con -h.
func flagNames(t *testing.T, action string) []string {
	t.Helper()
	var out bytes.Buffer
	c := testCLI(&out, &out)
	c.flagOut = &out
	_ = c.run(context.Background(), []string{"ext", action, "-h"})
	var names []string
	for _, m := range regexp.MustCompile(`(?m)^\s+-([A-Za-z][\w-]*)`).FindAllStringSubmatch(out.String(), -1) {
		names = append(names, m[1])
	}
	if len(names) == 0 {
		t.Fatalf("ext %s -h no lista opciones:\n%s", action, out.String())
	}
	return names
}

// Toda opción que declara un comando de ext sale en su uso (que es el mismo
// texto en `copysse help` y en `copysse ext help`); así no se desfasa.
func TestExtUsageListsEveryFlag(t *testing.T) {
	for _, action := range []string{"list", "diff", "copy", "export", "inspect", "import", "show", "rm", "push", "pull"} {
		section := extSection(t, extSynopsis, action)
		for _, n := range flagNames(t, action) {
			if n == "tool" { // alias largo de -t
				n = "t"
			}
			if n == "team" || n == "passphrase-stdin" && (action == "push" || action == "pull") {
				continue // --team solo se declara para rechazarla; en el espacio personal no se pide ninguna frase
			}
			if !regexp.MustCompile(`(^|[\s\[(|])--?` + regexp.QuoteMeta(n) + `([\s\]|,=)]|$)`).MatchString(section) {
				t.Errorf("ext %s: la opción %q no sale en su uso:\n%s", action, n, section)
			}
		}
	}
}

// `copysse help` y `copysse ext help` llevan el mismo uso de ext.
func TestExtUsageSingleSource(t *testing.T) {
	general, ext := usageText(), extUsageText()
	if !strings.Contains(general, extSynopsis) || !strings.Contains(ext, extSynopsis) {
		t.Errorf("el uso de ext no es el mismo en la ayuda general y en la de ext:\n%s", general)
	}
	for name, txt := range map[string]string{"general": general, "ext": ext} {
		if strings.Contains(txt, "{{") {
			t.Errorf("la ayuda %s deja un marcador sin rellenar:\n%s", name, txt)
		}
	}
	for _, flag := range []string{"--kind", "--codex-agents-dir", "--to :CUENTA", "--project"} {
		if !strings.Contains(general, flag) {
			t.Errorf("la ayuda general no menciona %s", flag)
		}
	}
}
