package hubstate

import (
	"crypto/sha256"
	"encoding/hex"
	"io"
	"os"

	"copysse/internal/app"
)

// Logs mide registros de conversación (app.LogStatter).
type Logs struct{}

var _ app.LogStatter = Logs{}

// LogStat lee path una vez y da su tamaño y su sha256.
func (Logs) LogStat(path string) (app.LogStat, error) {
	f, err := os.Open(path)
	if err != nil {
		return app.LogStat{}, err
	}
	defer f.Close()
	h := sha256.New()
	n, err := io.Copy(h, f)
	if err != nil {
		return app.LogStat{}, err
	}
	return app.LogStat{Size: n, SHA: hex.EncodeToString(h.Sum(nil))}, nil
}
