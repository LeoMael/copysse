package claude

import (
	"encoding/json"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"copysse/internal/app"
	"copysse/internal/infra/sys"
)

// slugRe es la forma del nombre de un plan (p. ej. «kind-crafting-stream»
// o «noble-whistling-kurzweil-of-<id>»): minúsculas, cifras y guiones, para
// que nunca salga de plans/.
var slugRe = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)

// hashRe es la forma del nombre de lo pegado (paste-cache/<hash>.txt) y
// hashRefRe, cómo lo nombra una línea de history.jsonl.
var (
	hashRe    = regexp.MustCompile(`^[0-9a-f]{8,64}$`)
	hashRefRe = regexp.MustCompile(`"contentHash"\s*:\s*"([^"]*)"`)
)

// addPlans añade los planes de la conversación del .jsonl chat: el «slug»
// de sus líneas es el nombre de su plan, plans/<slug>.md [LOCAL, 2026-11];
// los de sus subagentes serían plans/<slug>-agent-*.md [por verificar]. Si
// no se puede leer, el plan se queda (un resto, no un error).
func addPlans(out *app.SessionPurge, home, chat string) {
	s, err := scanSession(chat)
	if err != nil {
		return
	}
	dir := filepath.Join(home, "plans")
	for _, slug := range s.Slugs {
		if len(slug) > 200 || !slugRe.MatchString(slug) {
			continue
		}
		out.Paths = append(out.Paths, filepath.Join(dir, slug+".md"))
		out.Match = append(out.Match, app.PurgeMatch{Dir: dir, Prefix: slug + "-agent-", Suffix: ".md"})
	}
}

// addPastes añade lo pegado que Claude guarda aparte, por su contenido
// (paste-cache/<hash>.txt), y que solo nombran las líneas de history.jsonl
// de cwd (pastedContents.*.contentHash) [LOCAL, 2026-11]. Lo que nombra
// también otra carpeta, o una línea que no se entiende, se queda: el mismo
// texto pegado en otro proyecto es el mismo archivo.
func addPastes(out *app.SessionPurge, home, cwd string) {
	p := filepath.Join(home, historyFile)
	if fi, err := os.Lstat(p); err != nil || !fi.Mode().IsRegular() {
		return
	}
	f, err := os.Open(p)
	if err != nil {
		return
	}
	defer f.Close()
	mine, theirs := map[string]bool{}, map[string]bool{}
	if eachLine(f, func(b []byte) { pasteRefs(b, cwd, mine, theirs) }) != nil {
		return
	}
	for _, h := range slices.Sorted(maps.Keys(mine)) {
		if !theirs[h] {
			out.Paths = append(out.Paths, filepath.Join(home, "paste-cache", h+".txt"))
		}
	}
}

// pasteRefs apunta lo pegado que nombra la línea b de history.jsonl: en
// mine si es de cwd, si no en theirs (también si la línea no se entiende).
func pasteRefs(b []byte, cwd string, mine, theirs map[string]bool) {
	var l struct {
		Project string `json:"project"`
		Pasted  map[string]struct {
			ContentHash string `json:"contentHash"`
		} `json:"pastedContents"`
	}
	if json.Unmarshal(b, &l) != nil {
		for _, m := range hashRefRe.FindAllSubmatch(b, -1) {
			theirs[string(m[1])] = true
		}
		return
	}
	set := theirs
	if l.Project == cwd {
		set = mine
	}
	for _, p := range l.Pasted {
		if hashRe.MatchString(p.ContentHash) {
			set[p.ContentHash] = true
		}
	}
}

// addPidFiles añade los sessions/<pid>.json de procesos ya terminados que
// se abrieron en cwd o con una de las conversaciones own, y las llaves de
// su canal (sessions/<pid>.*.key) [LOCAL, 2026-11]. Con el proceso vivo no
// se tocan: es el agente todavía, o el pid ya es de otro.
func addPidFiles(out *app.SessionPurge, home, cwd string, own map[string]bool) {
	dir := filepath.Join(home, "sessions")
	entries, err := os.ReadDir(dir)
	if err != nil {
		return
	}
	for _, e := range entries {
		name, ok := strings.CutSuffix(e.Name(), ".json")
		pid, err := strconv.Atoi(name)
		if !ok || err != nil || pid <= 0 || strconv.Itoa(pid) != name || !e.Type().IsRegular() || sys.ProcessAlive(pid) {
			continue
		}
		f := readPidFile(filepath.Join(dir, e.Name()))
		if f.SessionID == "" || !own[f.SessionID] && f.Cwd != cwd {
			continue
		}
		out.Paths = append(out.Paths, filepath.Join(dir, e.Name()))
		out.Match = append(out.Match, app.PurgeMatch{Dir: dir, Prefix: name + ".", Suffix: ".key"})
	}
}
