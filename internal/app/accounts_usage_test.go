package app

import (
	"context"
	"testing"
	"time"

	"copysse/internal/app/apptest"
	"copysse/internal/domain"
)

// usageTool es fullTool con UsageReader: data por nombre de cuenta.
type usageTool struct {
	*fullTool
	data map[string]domain.Usage
	err  map[string]error
}

func (u *usageTool) Usage(_ context.Context, acc domain.Account) (domain.Usage, bool, error) {
	if err := u.err[acc.Name]; err != nil {
		return domain.Usage{}, false, err
	}
	d, ok := u.data[acc.Name]
	return d, ok, nil
}

func TestAccountUsage(t *testing.T) {
	e := newAccountsEnv()
	e.homes.existing["/home/u/.fake-alfa"] = true
	old, fresh := time.Unix(1000, 0), time.Unix(2000, 0)
	week := domain.UsageWindow{Kind: domain.UsageWeek, UsedPercent: 40}
	ut := &usageTool{fullTool: e.tool,
		data: map[string]domain.Usage{
			"default": {Owner: "u1", ReadAt: old, Windows: []domain.UsageWindow{{Kind: domain.UsageWeek, UsedPercent: 90}}},
			"alfa":    {Owner: "u1", ReadAt: fresh, Windows: []domain.UsageWindow{week}},
			"zeta":    {Owner: "u2", ReadAt: fresh}, // sin carpeta: no se lee
		}}
	e.build(apptest.Source[Tool]{ut, &bareTool{id: domain.ToolAgy}}, e.shell)
	rows, err := e.ov.Usage(context.Background(), domain.ToolClaude)
	if err != nil || len(rows) != 3 {
		t.Fatalf("Usage = %+v, %v", rows, err)
	}
	byName := map[string]UsageRow{}
	for _, r := range rows {
		byName[r.Account.Name] = r
	}
	// La principal y alfa son la misma cuenta (u1): las dos con el dato de alfa, el más reciente.
	for _, n := range []string{"default", "alfa"} {
		r := byName[n]
		if !r.Supported || r.Usage == nil || !r.Usage.ReadAt.Equal(fresh) || r.Usage.Windows[0].UsedPercent != 40 {
			t.Errorf("%s = %+v", n, r)
		}
	}
	if z := byName["zeta"]; !z.Supported || z.Usage != nil || z.Err != nil {
		t.Errorf("zeta sin carpeta = %+v", z)
	}

	ut.err = map[string]error{"alfa": errFake}
	rows, _ = e.ov.Usage(context.Background(), domain.ToolClaude)
	for _, r := range rows {
		if r.Account.Name == "alfa" && (r.Err == nil || r.Usage != nil) {
			t.Errorf("alfa con error = %+v", r)
		}
	}
}

func TestAccountUsageUnsupported(t *testing.T) {
	e := newAccountsEnv()
	rows, err := e.ov.Usage(context.Background(), domain.ToolClaude)
	if err != nil || len(rows) == 0 {
		t.Fatalf("Usage = %+v, %v", rows, err)
	}
	for _, r := range rows {
		if r.Supported || r.Usage != nil {
			t.Errorf("sin UsageReader = %+v", r)
		}
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	e.build(apptest.Source[Tool]{&usageTool{fullTool: e.tool}}, e.shell)
	if _, err := e.ov.Usage(ctx, domain.ToolClaude); err == nil {
		t.Error("con el contexto cancelado debería fallar")
	}
}

func TestUsageWindowMath(t *testing.T) {
	now := time.Unix(5000, 0)
	cases := []struct {
		w       domain.UsageWindow
		left    float64
		renewed bool
	}{
		{domain.UsageWindow{UsedPercent: 48}, 52, false},
		{domain.UsageWindow{UsedPercent: 120}, 0, false},
		{domain.UsageWindow{UsedPercent: -3}, 100, false},
		{domain.UsageWindow{UsedPercent: 100, ResetsAt: time.Unix(4999, 0)}, 0, true},
		{domain.UsageWindow{UsedPercent: 10, ResetsAt: time.Unix(5001, 0)}, 90, false},
	}
	for _, c := range cases {
		if c.w.LeftPercent() != c.left || c.w.Renewed(now) != c.renewed {
			t.Errorf("%+v: left %v renewed %v", c.w, c.w.LeftPercent(), c.w.Renewed(now))
		}
	}
}
