package codex

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"time"

	"copysse/internal/domain"
	"copysse/internal/infra/jsonlog"
)

// usageTries es cuántos rollouts, del más reciente al más antiguo, se miran
// buscando los límites (uno recién empezado aún no los lleva).
const usageTries = 5

// rateLine es un registro token_count con los límites que Codex recibió del
// servidor en ese turno.
type rateLine struct {
	Timestamp string `json:"timestamp"`
	Payload   struct {
		RateLimits *struct {
			Primary   *rateWindow `json:"primary"`
			Secondary *rateWindow `json:"secondary"`
			PlanType  string      `json:"plan_type"`
		} `json:"rate_limits"`
	} `json:"payload"`
}

type rateWindow struct {
	UsedPercent   *float64 `json:"used_percent"`
	WindowMinutes int      `json:"window_minutes"`
	ResetsAt      int64    `json:"resets_at"`
}

// Usage lee los últimos límites que Codex apuntó en los rollouts de la
// cuenta. No ejecuta codex ni usa la red.
func (t *Tool) Usage(ctx context.Context, acc domain.Account) (domain.Usage, bool, error) {
	paths, err := walkRollouts(filepath.Join(acc.Home, SessionsDir))
	if err != nil {
		return domain.Usage{}, false, fmt.Errorf("recorrer las conversaciones: %w", err)
	}
	for _, p := range newestFirst(paths, usageTries) {
		if err := ctx.Err(); err != nil {
			return domain.Usage{}, false, err
		}
		if u, ok := usageIn(p); ok {
			return u, true, nil
		}
	}
	return domain.Usage{}, false, nil
}

// newestFirst son las n rutas modificadas más recientemente.
func newestFirst(paths []string, n int) []string {
	type item struct {
		p string
		t time.Time
	}
	items := make([]item, 0, len(paths))
	for _, p := range paths {
		if fi, err := os.Stat(p); err == nil {
			items = append(items, item{p, fi.ModTime()})
		}
	}
	sort.Slice(items, func(i, j int) bool { return items[i].t.After(items[j].t) })
	out := make([]string, 0, n)
	for i := 0; i < len(items) && i < n; i++ {
		out = append(out, items[i].p)
	}
	return out
}

// usageIn busca el último registro con límites del rollout p (en su final
// si es grande).
func usageIn(p string) (domain.Usage, bool) {
	f, err := os.Open(p)
	if err != nil {
		return domain.Usage{}, false
	}
	defer f.Close()
	fi, err := f.Stat()
	if err != nil {
		return domain.Usage{}, false
	}
	sample, err := jsonlog.Read(f, fi.Size())
	if err != nil {
		return domain.Usage{}, false
	}
	lines := sample.Lines()
	for i := len(lines) - 1; i >= 0; i-- {
		if !bytes.Contains(lines[i], []byte(`"rate_limits"`)) {
			continue
		}
		if u, ok := usageOf(lines[i]); ok {
			return u, true
		}
	}
	return domain.Usage{}, false
}

func usageOf(line []byte) (domain.Usage, bool) {
	var l rateLine
	if !jsonlog.Decode(line, &l) || l.Payload.RateLimits == nil {
		return domain.Usage{}, false
	}
	rl := l.Payload.RateLimits
	u := domain.Usage{Plan: rl.PlanType}
	if at, err := time.Parse(time.RFC3339Nano, l.Timestamp); err == nil {
		u.ReadAt = at
	}
	for _, w := range []*rateWindow{rl.Primary, rl.Secondary} {
		if w != nil && w.UsedPercent != nil {
			u.Windows = append(u.Windows, w.window())
		}
	}
	return u, len(u.Windows) > 0
}

func (w *rateWindow) window() domain.UsageWindow {
	out := domain.UsageWindow{Minutes: w.WindowMinutes, UsedPercent: *w.UsedPercent, Kind: domain.UsageOther}
	switch w.WindowMinutes {
	case 5 * 60:
		out.Kind = domain.UsageFiveHours
	case 7 * 24 * 60:
		out.Kind = domain.UsageWeek
	}
	if w.ResetsAt > 0 {
		out.ResetsAt = time.Unix(w.ResetsAt, 0)
	}
	return out
}
