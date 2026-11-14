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
		id, pid := readPidFile(filepath.Join(dir, name))
		if id != "" && sys.ProcessAlive(pid) {
			res[id] = pid
		}
	}
	return res
}

// readPidFile devuelve el sessionId y el pid de un sessions/<pid>.json; ""
// si no se puede leer.
func readPidFile(p string) (string, int) {
	b, err := os.ReadFile(p)
	if err != nil {
		return "", 0
	}
	var info struct {
		PID       int    `json:"pid"`
		SessionID string `json:"sessionId"`
	}
	if json.Unmarshal(b, &info) != nil || info.SessionID == "" {
		return "", 0
	}
	if info.PID == 0 {
		info.PID, _ = strconv.Atoi(strings.TrimSuffix(filepath.Base(p), ".json"))
	}
	return info.SessionID, info.PID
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
