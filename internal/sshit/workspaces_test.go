//go:build sshit

package sshit

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const (
	loosePass = "frase-de-lo-suelto-42"
	wsMark    = "marca-que-no-debe-verse-en-claro"
)

// testWorkspaces: con un sshd de verdad, un workspace con frase, uno sin
// cifrar y lo suelto, entre dos equipos. Deja «personal» como el último usado.
func testWorkspaces(t *testing.T, w *world, a, b *machine) {
	cwd := a.project()
	id := "9a1b2c3d-1111-4222-8333-444455556666"
	a.newChat(cwd, id, wsMark)
	inStore := func(space string) bool {
		_, ok := w.execOK("grep -rqa " + wsMark + " " + hubDir + "/spaces/" + space)
		return ok
	}
	expect(t, a.run(spacePass+"\n", "space", "new", "trabajo", "--encrypted", "--passphrase-stdin", "--json"), 0, "space new trabajo")
	if d := expect(t, a.run("", "push", id, "-y", "--json"), 0, "push"); d["space"] != "trabajo" || inStore("trabajo") {
		t.Fatalf("con frase, en claro en el servidor: %v", d)
	}
	if r := b.run("", "pull", "--space", "trabajo", "--list", "--json"); r.code != 1 || errCode(r) != "not_connected" {
		t.Fatalf("B sin la frase: %d %s", r.code, r.stdout)
	}
	testPairing(t, a, b)
	expect(t, b.run("", "pull", id, "--space", "trabajo", "--cwd", b.project(), "-y", "--json"), 0, "B lo trae")

	expect(t, a.run("", "space", "new", "notas", "--plain", "-y", "--json"), 3, "sin cifrar pide aceptarlo")
	expect(t, a.run("", "space", "new", "notas", "--plain", "--accept", "plain_space", "--json"), 0, "space new notas")
	expect(t, a.run("", "push", id, "--space", "notas", "-y", "--json"), 0, "push a notas")
	if r := b.run("", "pull", "--space", "notas", "--list", "--json"); len(list(expect(t, r, 0, "B lista notas"), "chats")) == 0 {
		t.Fatalf("B no ve lo de notas: %s", r.stdout)
	}
	testLoose(t, a, b, id)
	testServerRun(t, w, a, id)

	s := expect(t, a.run("", "server", "summary", "--json"), 0, "summary")
	if len(list(s, "workspaces")) != 3 || len(s["errors"].(map[string]any)) != 0 {
		t.Fatalf("summary: %v", s)
	}
	// Un servidor que convierte «trabajo» en uno sin cifrar no recibe nada.
	info := hubDir + "/spaces/trabajo/space.json"
	w.exec("cp -p " + info + " /tmp/space.json && sed -i 's/\"encrypted\":true/\"encrypted\":false/' " + info)
	if r := a.run("", "push", id, "--space", "trabajo", "-y", "--accept", "plain_space", "--json"); r.code != 8 || errCode(r) != "space_downgrade" {
		t.Fatalf("rebajado: %d %s", r.code, r.stdout)
	}
	w.exec("cp -p /tmp/space.json " + info)
	for _, name := range []string{"trabajo", "notas"} {
		expect(t, a.run("", "space", "rm", name, "--accept", "space_rm", "--json"), 0, "space rm "+name)
	}
	if out := w.exec("ls " + hubDir + "/spaces"); strings.Contains(out, "trabajo") || strings.Contains(out, "notas") {
		t.Fatalf("siguen en el servidor: %s", out)
	}
	expect(t, a.run("", "space", "open", "personal", "--json"), 0, "A vuelve a personal")
	expect(t, b.run("", "space", "open", "personal", "--json"), 0, "B vuelve a personal")
}

func testLoose(t *testing.T, a, b *machine, id string) {
	d := expect(t, a.run(loosePass+"\n", "push", id, "--loose", "--passphrase-stdin", "-y", "--json"), 0, "push --loose")
	item := list(d, "loose")[0].(map[string]any)
	loose := item["id"].(string)
	if item["title"] != nil || item["chat_id"] != nil {
		t.Fatalf("el servidor ve de más: %v", item)
	}
	if l := expect(t, b.run("", "loose", "ls", "--json"), 0, "loose ls"); len(list(l, "items")) != 1 {
		t.Fatalf("loose ls: %v", l)
	}
	expect(t, b.run("frase-equivocada-7\n", "pull", loose, "--passphrase-stdin", "--cwd", b.project(), "-y", "--json"), 8, "frase equivocada")
	// B ya la tiene en esa carpeta (la trajo de «trabajo»): sin --force no se pisa.
	pull := []string{"pull", loose, "--passphrase-stdin", "--cwd", b.project(), "-y", "--json"}
	expect(t, b.run(loosePass+"\n", pull...), 1, "pull suelto de una que ya está")
	expect(t, b.run(loosePass+"\n", append(pull, "--force")...), 0, "pull suelto")
	expect(t, b.run("", "loose", "rm", loose, "--accept", "loose_rm", "--json"), 0, "loose rm")
}

// testPairing: B abre «trabajo» con el código que da A, que vale una vez.
func testPairing(t *testing.T, a, b *machine) {
	t.Helper()
	file := filepath.Join(a.home, "codigo.txt")
	r := a.run("", "space", "pair", "trabajo", "--code-file", file, "--json")
	expect(t, r, 0, "space pair")
	code, err := os.ReadFile(file)
	must(t, err)
	if strings.Contains(r.stdout+r.stderr, strings.TrimSpace(string(code))) {
		t.Fatal("el código sale en la salida")
	}
	open := []string{"space", "open", "trabajo", "--code", "--passphrase-stdin", "--json"}
	if r := b.run("0000-1111-2222\n", open...); r.code != 8 || errCode(r) != "wrong_passphrase" {
		t.Fatalf("otro código: %d %s", r.code, r.stdout)
	}
	if d := expect(t, b.run(string(code), open...), 0, "B lo abre con el código"); d["opened"] != true {
		t.Fatalf("space open --code: %v", d)
	}
}

// testServerRun: una guardada se usa en el servidor (sin mandar ninguna cuenta)
// y, al volver, su versión nueva queda también en su workspace.
func testServerRun(t *testing.T, w *world, a *machine, id string) {
	t.Helper()
	run := []string{"server", "run", id, "--space", "trabajo", "--no-project", "--auth", "login", "-y", "--json"}
	d := expect(t, a.run("", run...), 0, "server run")
	if d["space"] != "trabajo" || d["chat"] != "claude:"+id || d["auth"] != "login" || len(list(d, "attach")) == 0 {
		t.Fatalf("server run: %v", d)
	}
	w.exec("for i in $(seq 30); do grep -rqs desde-el-servidor /home/copysse/.claude/projects/*/" + id + ".jsonl && exit 0; sleep 1; done; exit 1")
	back := expect(t, a.run("", "handoff", "back", "--id", d["id"].(string), "--stop", "-y", "--json"), 0, "handoff back")
	saved, _ := back["saved"].(map[string]any)
	if saved["space"] != "trabajo" || saved["rev"] != float64(2) || !a.hasText("desde-el-servidor") {
		t.Fatalf("vuelta: %v", back)
	}
	if out, _ := w.execOK("ls -A " + hoWork); strings.Contains(out, d["tmux"].(string)[len("copysse-claude-"):]) {
		t.Fatalf("la carpeta de trabajo sigue en el servidor: %s", out)
	}
}
