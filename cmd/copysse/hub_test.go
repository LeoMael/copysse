package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// hubCLI prepara un servidor falso (un ssh que ejecuta la orden con sh en
// una carpeta) y un HOME aislado con una conversación de Claude.
func hubCLI(t *testing.T) (home, proj string) {
	home = isolate(t)
	srv := filepath.Join(home, "servidor")
	mustMkdir(t, srv)
	fakeBin(t, home, "ssh", "#!/bin/sh\nwhile [ $# -gt 0 ]; do case $1 in --) shift; break;; -o|-i) shift 2;; *) shift;; esac; done\n"+
		"shift\ncd "+srv+" && HOME="+srv+" PATH='"+pathWithout("copysse")+"' exec sh -c \"$*\"\n")
	t.Setenv("XDG_RUNTIME_DIR", "")
	proj = filepath.Join(home, "web")
	dir := filepath.Join(home, ".claude", "projects", encodeDir(proj))
	mustMkdir(t, dir)
	mustMkdir(t, proj)
	line := `{"type":"user","cwd":"` + proj + `","sessionId":"` + sessID + `","message":{"role":"user","content":"hola"}}` + "\n"
	if err := os.WriteFile(filepath.Join(dir, sessID+".jsonl"), []byte(line), 0o600); err != nil {
		t.Fatal(err)
	}
	return home, proj
}

// pathWithout es el PATH sin las carpetas donde está instalado bin: el
// «servidor» de las pruebas no ve el copysse de este equipo.
func pathWithout(bin string) string {
	var out []string
	for _, dir := range filepath.SplitList(os.Getenv("PATH")) {
		if _, err := os.Stat(filepath.Join(dir, bin)); err != nil {
			out = append(out, dir)
		}
	}
	return strings.Join(out, string(os.PathListSeparator))
}

// jsonRun ejecuta copysse con stdin y devuelve el código y el objeto JSON.
func jsonRun(t *testing.T, stdin string, args ...string) (int, map[string]any, string) {
	t.Helper()
	f := filepath.Join(t.TempDir(), "stdin")
	if err := os.WriteFile(f, []byte(stdin), 0o600); err != nil {
		t.Fatal(err)
	}
	in, err := os.Open(f)
	if err != nil {
		t.Fatal(err)
	}
	defer in.Close()
	old := testIO.promptIn
	testIO.promptIn = in
	defer func() { testIO.promptIn = old }()
	var out, errb bytes.Buffer
	code := realMain(args, &out, &errb)
	var obj map[string]any
	if strings.Contains(strings.Join(args, " "), "--json") {
		if err := json.Unmarshal(out.Bytes(), &obj); err != nil || obj["v"] != float64(1) {
			t.Fatalf("%v: no es un objeto v:1: %q (%s)", args, out.String(), errb.String())
		}
		if strings.Count(strings.TrimSpace(out.String()), "\n") != 0 {
			t.Fatalf("%v: más de un objeto: %q", args, out.String())
		}
	}
	return code, obj, out.String() + errb.String()
}

func TestHubCommands(t *testing.T) {
	_, proj := hubCLI(t)
	if code, _, _ := jsonRun(t, "", "server", "ls", "--json"); code != 0 {
		t.Fatalf("ls vacío: %d", code)
	}
	if code, obj, _ := jsonRun(t, "", "push", "--json"); code != 2 || obj["error"].(map[string]any)["code"] != "usage" {
		t.Fatalf("sin servidor: %d %v", code, obj)
	}
	if code, obj, _ := jsonRun(t, "", "server", "add", "vps", "leo@vps", "--json"); code != 0 ||
		obj["data"].(map[string]any)["space"] != "" || obj["data"].(map[string]any)["last_used"] != true {
		t.Fatalf("add sin frase solo conecta: %d %v", code, obj)
	}
	if code, obj, _ := jsonRun(t, "", "server", "forget", "vps", "-y", "--json"); code != 0 ||
		obj["data"].(map[string]any)["keys"] != "kept" {
		t.Fatalf("forget: %d %v", code, obj)
	}
	if code, obj, _ := jsonRun(t, "frase-larga-de-prueba\n", "server", "add", "vps", "leo@vps", "--passphrase-stdin", "--json"); code != 0 ||
		obj["data"].(map[string]any)["created"] != true {
		t.Fatalf("add: %d %v", code, obj)
	}
	code, obj, _ := jsonRun(t, "", "push", "--project", proj, "--json")
	if code != 3 || obj["confirm"] == nil || obj["preview"] == nil {
		t.Fatalf("push sin -y: %d %v", code, obj)
	}
	if code, _, _ := jsonRun(t, "", "push", "--project", proj, "-y", "--json"); code != 0 {
		t.Fatalf("push: %d", code)
	}
	if code, obj, _ := jsonRun(t, "", "pull", "--list", "--project", proj, "--json"); code != 0 ||
		len(obj["data"].(map[string]any)["chats"].([]any)) != 1 {
		t.Fatalf("pull --list: %d %v", code, obj)
	}
	if code, _, _ := jsonRun(t, "", "pull", "--project", proj, "-y", "--json"); code != 0 {
		t.Fatalf("pull: %d", code)
	}
	if code, _, _ := jsonRun(t, "", "server", "check", "-y", "--json"); code != 0 {
		t.Fatalf("check: %d", code)
	}
	if code, _, _ := jsonRun(t, "", "push", "--account", "--team", "acme", "--json"); code != 2 {
		t.Fatalf("--account --team: %d", code)
	}
	if code, _, _ := jsonRun(t, "", "push", "--team", "acme", "--json"); code != 2 {
		t.Fatalf("--team (fase 2): %d", code)
	}
	if code, _, _ := jsonRun(t, "", "server", "ls", "--accounts", "--json"); code != 0 {
		t.Fatalf("ls --accounts: %d", code)
	}
	// Modo terminal: falta confirmar una de peligro → código 3 con la pista.
	code, _, text := jsonRun(t, "", "server", "rm", "vps", "--purge", "-y")
	if code != 3 || !strings.Contains(text, "--accept purge") {
		t.Fatalf("rm --purge: %d %s", code, text)
	}
	if code, _, text := jsonRun(t, "", "server", "rm", "vps", "-y"); code != 0 || !strings.Contains(text, "quitado") {
		t.Fatalf("rm: %d %s", code, text)
	}
}

func TestHubUsage(t *testing.T) {
	hubCLI(t)
	for _, args := range [][]string{{"server", "add", "solo"}, {"server", "rm"}, {"server", "check", "a", "b"},
		{"server", "setup"}, {"server", "nada"}, {"pull", "--nada"}} {
		if code, _, _ := jsonRun(t, "", args...); code != 2 {
			t.Errorf("%v: código %d", args, code)
		}
	}
	var out bytes.Buffer
	if code := realMain([]string{"server", "help"}, &out, &out); code != 0 || !strings.Contains(out.String(), "server setup") {
		t.Fatal("ayuda")
	}
	got := shareAccountArgs([]string{"--account", "--ttl", "2h", "--account", "work", "x", "--account"})
	if strings.Join(got, " ") != "--share-account --ttl 2h --account work x --share-account" {
		t.Fatalf("shareAccountArgs: %v", got)
	}
}
