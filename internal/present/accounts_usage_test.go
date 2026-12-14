package present

import (
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"copysse/internal/app"
	"copysse/internal/domain"
	"copysse/internal/present/jsonv1"
)

func usageRows(now time.Time) []app.UsageRow {
	acc := func(name string) domain.Account {
		return domain.Account{Tool: domain.ToolClaude, Name: name, Command: "claude" + name}
	}
	return []app.UsageRow{
		{Account: acc("default"), Supported: true, Usage: &domain.Usage{ReadAt: now.Add(-3 * time.Minute), Windows: []domain.UsageWindow{
			{Kind: domain.UsageFiveHours, UsedPercent: 1.6, ResetsAt: now.Add(time.Hour)},
			{Kind: domain.UsageWeek, Scope: "Opus", UsedPercent: 100, ResetsAt: now.Add(-time.Minute)},
		}}},
		{Account: acc("2"), Supported: true},
		{Account: acc("3"), Supported: true, Err: errors.New("roto")},
		{Account: domain.Account{Tool: domain.ToolAgy, Name: "default"}},
	}
}

func TestAccountsUsageText(t *testing.T) {
	now := time.Date(2026, 12, 14, 12, 0, 0, 0, time.Local)
	text := strings.Join(texts(AccountsUsage(usageRows(now), now)), "\n")
	for _, want := range []string{"5 h: queda 98 %, se renueva a las 13:00", "semana (Opus): se renovó", "hace 3 min",
		"sin dato todavía", "no se pudo leer", "no lo apunta en disco"} {
		if !strings.Contains(text, want) {
			t.Errorf("falta %q en:\n%s", want, text)
		}
	}
	if got := resetWhen(time.Date(2026, 12, 15, 22, 59, 0, 0, time.Local), now); got != "el mar 15 a las 22:59" {
		t.Errorf("resetWhen = %q", got)
	}
	if got := sinceLong(now.Add(-72*time.Hour), now); got != "3 días" {
		t.Errorf("sinceLong = %q", got)
	}
}

func TestAccountsUsageJSON(t *testing.T) {
	now := time.Date(2026, 12, 14, 12, 0, 0, 0, time.UTC)
	got := jsonv1.AccountUsageList(usageRows(now), now).Accounts
	states := []string{jsonv1.UsageOK, jsonv1.UsageNoData, jsonv1.UsageError, jsonv1.UsageUnsupported}
	for i, s := range states {
		if got[i].State != s || got[i].Windows == nil {
			t.Errorf("%d: %+v", i, got[i])
		}
	}
	w := got[0].Windows
	if w[0].LeftPercent != 98.4 || w[0].Renewed || !w[1].Renewed || w[1].Scope != "Opus" || got[0].ReadAt != "2026-12-14T11:57:00Z" {
		t.Errorf("ventanas = %+v, read_at %s", w, got[0].ReadAt)
	}
}

func texts(ls Lines) []string {
	out := make([]string, len(ls))
	for i, l := range ls {
		out[i] = l.Text
	}
	return out
}

func TestAccountsUsageLive(t *testing.T) {
	now := time.Date(2026, 12, 14, 12, 0, 0, 0, time.Local)
	agy := func(name string) domain.Account { return domain.Account{Tool: domain.ToolAgy, Name: name} }
	rows := []app.UsageRow{
		{Account: agy("default"), Live: true},
		{Account: agy("2"), Live: true, Usage: &domain.Usage{ReadAt: now, Windows: []domain.UsageWindow{
			{Kind: domain.UsageFiveHours, Scope: "Gemini", UsedPercent: 23, ResetsAt: now.Add(time.Hour)}}}},
		{Account: agy("3"), Live: true, Err: fmt.Errorf("lo que queda en 3: %w", errors.New("agy no responde"))},
	}
	text := strings.Join(texts(AccountsUsage(rows, now)), "\n")
	for _, want := range []string{"se pregunta en vivo: copysse account usage --live", "5 h (Gemini): queda 77 %", "ahora",
		"no se pudo preguntar: agy no responde", "(ahora = preguntado en vivo"} {
		if !strings.Contains(text, want) {
			t.Errorf("falta %q en:\n%s", want, text)
		}
	}
	got := jsonv1.AccountUsageList(rows, now).Accounts
	if got[0].State != jsonv1.UsageLive || !got[0].Live || got[1].State != jsonv1.UsageOK || got[2].State != jsonv1.UsageError {
		t.Errorf("JSON = %+v", got)
	}
}
