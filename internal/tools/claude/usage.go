package claude

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"time"

	"copysse/internal/domain"
)

// maxClaudeJSON es lo más que se lee de un .claude.json para los límites.
const maxClaudeJSON = 64 << 20

// usageWindows son las ventanas de cachedUsageUtilization que se muestran,
// en orden. Las demás claves (nombres internos sin documentar) se ignoran.
var usageWindows = []struct {
	key   string
	kind  domain.UsageKind
	scope string
	mins  int
}{
	{"five_hour", domain.UsageFiveHours, "", 5 * 60},
	{"seven_day", domain.UsageWeek, "", 7 * 24 * 60},
	{"seven_day_opus", domain.UsageWeek, "Opus", 7 * 24 * 60},
	{"seven_day_sonnet", domain.UsageWeek, "Sonnet", 7 * 24 * 60},
}

// cachedUsage es cachedUsageUtilization de .claude.json: lo que Claude Code
// apuntó la última vez que preguntó por los límites de la cuenta. Formato
// interno sin documentar: si cambia, no hay dato (nunca un error).
type cachedUsage struct {
	FetchedAtMs int64                      `json:"fetchedAtMs"`
	AccountUUID string                     `json:"accountUuid"`
	Utilization map[string]json.RawMessage `json:"utilization"`
}

type usageEntry struct {
	Utilization *float64 `json:"utilization"`
	ResetsAt    *string  `json:"resets_at"`
}

// Usage lee los límites que Claude Code dejó en el .claude.json de la cuenta.
// No ejecuta claude ni usa la red.
func (t *Tool) Usage(ctx context.Context, acc domain.Account) (domain.Usage, bool, error) {
	p := t.usagePath(acc)
	if p == "" {
		return domain.Usage{}, false, nil
	}
	cached, err := readCachedUsage(p)
	if err != nil || cached == nil {
		return domain.Usage{}, false, err
	}
	u := domain.Usage{Owner: cached.AccountUUID}
	if cached.FetchedAtMs > 0 {
		u.ReadAt = time.UnixMilli(cached.FetchedAtMs)
	}
	for _, w := range usageWindows {
		if win, ok := usageWindow(cached.Utilization[w.key]); ok {
			win.Kind, win.Scope, win.Minutes = w.kind, w.scope, w.mins
			u.Windows = append(u.Windows, win)
		}
	}
	return u, len(u.Windows) > 0, ctx.Err()
}

// usagePath es el .claude.json de acc: el de su carpeta si Claude la recibe
// en CLAUDE_CONFIG_DIR y, si no, ~/.claude.json. La principal usa el de su
// carpeta solo si existe: con CLAUDE_CONFIG_DIR apuntando a otra cuenta
// (copysse lanzado desde dentro de ella), el suyo sigue en ~/.claude.json.
func (t *Tool) usagePath(acc domain.Account) string {
	if dir := configDirFor(acc); dir != "" {
		if !filepath.IsAbs(dir) {
			return ""
		}
		p := filepath.Join(dir, ".claude.json")
		if _, err := os.Stat(p); err == nil || !acc.IsMain() {
			return p
		}
	}
	home, err := t.userHome()
	if err != nil || !filepath.IsAbs(home) {
		return ""
	}
	return filepath.Join(home, ".claude.json")
}

// readCachedUsage devuelve nil sin error si el archivo no existe, no es JSON
// o no tiene el dato.
func readCachedUsage(p string) (*cachedUsage, error) {
	f, err := os.Open(p)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("abrir %s: %w", filepath.Base(p), err)
	}
	defer f.Close()
	data, err := io.ReadAll(io.LimitReader(f, maxClaudeJSON+1))
	if err != nil {
		return nil, fmt.Errorf("leer %s: %w", filepath.Base(p), err)
	}
	if len(data) > maxClaudeJSON {
		return nil, nil
	}
	var doc struct {
		Cached *cachedUsage `json:"cachedUsageUtilization"`
	}
	if json.Unmarshal(data, &doc) != nil {
		return nil, nil
	}
	return doc.Cached, nil
}

func usageWindow(raw json.RawMessage) (domain.UsageWindow, bool) {
	var e usageEntry
	if len(raw) == 0 || json.Unmarshal(raw, &e) != nil || e.Utilization == nil {
		return domain.UsageWindow{}, false
	}
	w := domain.UsageWindow{UsedPercent: *e.Utilization}
	if e.ResetsAt != nil {
		if at, err := time.Parse(time.RFC3339Nano, *e.ResetsAt); err == nil {
			w.ResetsAt = at
		}
	}
	return w, true
}
