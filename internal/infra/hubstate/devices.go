package hubstate

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"

	"copysse/internal/domain"
	"copysse/internal/infra/sys"
)

// maxStateFile es lo más grande que se lee de un estado para esto.
const maxStateFile = 16 << 20

// OwnDevices son los nombres de equipo con los que este se declaró al unirse
// a sus grupos, según su propio estado (nunca según un servidor). Lo que no se
// puede leer se salta.
func (s Store) OwnDevices() []string {
	root := s.Dir
	if root == "" {
		d, err := sys.ConfigDir()
		if err != nil {
			return nil
		}
		root = filepath.Join(d, "hub")
	}
	files, _ := filepath.Glob(filepath.Join(root, "*", "*"+stateExt))
	var out []string
	for _, f := range files {
		if d := consentDevice(f); d != "" && !slices.Contains(out, d) {
			out = append(out, d)
		}
	}
	return out
}

func consentDevice(p string) string {
	fi, err := os.Lstat(p)
	if err != nil || !fi.Mode().IsRegular() || fi.Size() > maxStateFile {
		return ""
	}
	data, err := os.ReadFile(p)
	if err != nil {
		return ""
	}
	var st domain.SyncState
	if json.Unmarshal(data, &st) != nil || st.Team == nil {
		return ""
	}
	return st.Team.Member.Device
}
