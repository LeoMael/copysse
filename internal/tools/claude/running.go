package claude

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"copysse/internal/infra/sys"
)

// runningSessionIDs lee <home>/sessions/<pid>.json y devuelve sessionId →
// pid de las sesiones cuyo proceso sigue vivo.
func runningSessionIDs(home string) map[string]int {
	res := map[string]int{}
	dir := filepath.Join(home, "sessions")
	entries, err := os.ReadDir(dir)
	if err != nil {
		return res
	}
	for _, e := range entries {
		name := e.Name()
		if !e.Type().IsRegular() || !strings.HasSuffix(name, ".json") {
			continue
		}
		f := readPidFile(filepath.Join(dir, name))
		if f.SessionID != "" && sys.ProcessAlive(f.PID) {
			res[f.SessionID] = f.PID
		}
	}
	return res
}

// pidFile es lo que interesa de un sessions/<pid>.json: el proceso, su
// conversación y la carpeta donde se abrió.
type pidFile struct {
	PID       int    `json:"pid"`
	SessionID string `json:"sessionId"`
	Cwd       string `json:"cwd"`
	// StartedAt es cuándo se escribió: milisegundos unix o una fecha (que
	// falte o no se entienda no invalida lo demás).
	StartedAt json.RawMessage `json:"startedAt"`
}

// readPidFile lee un sessions/<pid>.json; vacío si no se puede leer o no
// tiene sessionId.
func readPidFile(p string) pidFile {
	b, err := os.ReadFile(p)
	if err != nil {
		return pidFile{}
	}
	var info pidFile
	if json.Unmarshal(b, &info) != nil || info.SessionID == "" {
		return pidFile{}
	}
	if info.PID == 0 {
		info.PID, _ = strconv.Atoi(strings.TrimSuffix(filepath.Base(p), ".json"))
	}
	return info
}

// markRunning marca las sesiones abiertas ahora.
func markRunning(home string, sessions []*session) {
	if len(sessions) == 0 {
		return
	}
	running := runningSessionIDs(home)
	for _, s := range sessions {
		_, s.Running = running[s.ID]
	}
}
