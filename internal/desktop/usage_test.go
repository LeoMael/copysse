package desktop

import (
	"errors"
	"testing"
	"time"

	"copysse/internal/app"
	"copysse/internal/domain"
)

func TestAccountsUsage(t *testing.T) {
	h := newHarness(t)
	now := h.api.d.Clock()
	claude := func(name string) domain.Account { return domain.Account{Tool: domain.ToolClaude, Name: name} }
	h.api.d.Overview = fakeOverview{usage: []app.UsageRow{
		{Account: claude("default"), Supported: true, Usage: &domain.Usage{ReadAt: now.Add(-time.Minute), Plan: "max",
			Windows: []domain.UsageWindow{
				{Kind: domain.UsageFiveHours, UsedPercent: 12.34, ResetsAt: now.Add(time.Hour)},
				{Kind: domain.UsageWeek, UsedPercent: 100, ResetsAt: now.Add(-time.Second)},
			}}},
		{Account: claude("2"), Supported: true},
		{Account: claude("3"), Supported: true, Err: errors.New("roto\x1b[31m")},
		{Account: domain.Account{Tool: domain.ToolAgy, Name: "default"}},
	}}
	got, err := h.api.AccountsUsage("")
	if err != nil || len(got) != 4 {
		t.Fatalf("AccountsUsage = %+v, %v", got, err)
	}
	if got[0].State != "ok" || got[0].Plan != "max" || got[0].ReadAt != "2026-11-14T10:29:00Z" || len(got[0].Windows) != 2 {
		t.Fatalf("con dato = %+v", got[0])
	}
	if w := got[0].Windows; w[0].LeftPercent != 87.7 || w[0].UsedPercent != 12.3 || w[0].Renewed || !w[1].Renewed || w[0].ResetsAt == "" {
		t.Errorf("ventanas = %+v", w)
	}
	for i, want := range []string{"ok", "no_data", "error", "unsupported"} {
		if got[i].State != want || got[i].Windows == nil {
			t.Errorf("%d = %+v", i, got[i])
		}
	}
	if got[2].Error == "" || got[2].Error != san(got[2].Error) {
		t.Errorf("error sin sanear: %q", got[2].Error)
	}
}
