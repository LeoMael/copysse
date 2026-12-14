package agy

import (
	"bytes"
	"encoding/json"
	"errors"
	"sort"
	"strings"
	"time"

	"copysse/internal/domain"
	"copysse/internal/infra/text"
)

// usageReply es la salida de `agy --output-format json -p "/usage"`.
// Formato sin documentar (comprobado con 1.5.21 y 1.5.30): lo que no
// encaja es un error, nunca un dato inventado.
type usageReply struct {
	Status   string `json:"status"`
	NumTurns int    `json:"num_turns"`
	Command  *struct {
		Name string `json:"name"`
		Data struct {
			Groups []usageGroup `json:"groups"`
		} `json:"data"`
	} `json:"command"`
}

type usageGroup struct {
	Name    string `json:"name"`
	Buckets []struct {
		Window    string   `json:"window"`
		Remaining *float64 `json:"remaining_fraction"`
		ResetTime string   `json:"reset_time"`
	} `json:"buckets"`
}

// groupScopes nombra los grupos de modelos que se conocen.
var groupScopes = map[string]string{"Gemini Models": "Gemini", "Claude and GPT models": "Claude y GPT"}

var errNotUsage = errors.New("agy no respondió a /usage como una orden (¿versión antigua?)")

func parseUsage(stdout []byte, now time.Time) (domain.Usage, error) {
	var r usageReply
	if i := bytes.IndexByte(stdout, '{'); i < 0 || json.Unmarshal(stdout[i:], &r) != nil {
		return domain.Usage{}, errors.New("agy dio una respuesta que no se entiende")
	}
	// Si llegó al modelo como mensaje, hay turnos y no hay orden.
	if r.Command == nil || r.Command.Name != "usage" || r.NumTurns != 0 {
		return domain.Usage{}, errNotUsage
	}
	u := domain.Usage{ReadAt: now}
	for _, g := range r.Command.Data.Groups {
		u.Windows = append(u.Windows, groupWindows(g)...)
	}
	if len(u.Windows) == 0 {
		return domain.Usage{}, errors.New("agy no dijo ningún límite")
	}
	return u, nil
}

func groupWindows(g usageGroup) []domain.UsageWindow {
	scope, ok := groupScopes[g.Name]
	if !ok {
		scope = text.Trunc(text.Sanitize(strings.TrimSuffix(strings.TrimSuffix(g.Name, " Models"), " models")), 30)
	}
	var out []domain.UsageWindow
	for _, b := range g.Buckets {
		if b.Remaining == nil {
			continue
		}
		w := domain.UsageWindow{Scope: scope, UsedPercent: (1 - *b.Remaining) * 100, Kind: domain.UsageOther}
		switch b.Window {
		case "5h":
			w.Kind, w.Minutes = domain.UsageFiveHours, 5*60
		case "weekly":
			w.Kind, w.Minutes = domain.UsageWeek, 7*24*60
		}
		// reset_time de 1970 = aún sin empezar a gastar.
		if at, err := time.Parse(time.RFC3339Nano, b.ResetTime); err == nil && at.Year() > 2000 {
			w.ResetsAt = at
		}
		out = append(out, w)
	}
	// Dentro de cada grupo, la de 5 h antes que la semanal (como Claude y Codex).
	sort.SliceStable(out, func(i, j int) bool { return kindOrder[out[i].Kind] < kindOrder[out[j].Kind] })
	return out
}

var kindOrder = map[domain.UsageKind]int{domain.UsageFiveHours: 0, domain.UsageWeek: 1, domain.UsageOther: 2}
