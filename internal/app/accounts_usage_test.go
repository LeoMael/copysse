package app

import (
	"context"
	"errors"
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

// liveTool es fullTool con UsageProber (como agy: no lo apunta en disco).
type liveTool struct {
	*fullTool
	calls int
	err   error
}

func (l *liveTool) ProbeUsage(_ context.Context, acc domain.Account) (domain.Usage, error) {
	l.calls++
	if l.err != nil {
		return domain.Usage{}, l.err
	}
	return domain.Usage{Owner: acc.Name, Windows: []domain.UsageWindow{{Kind: domain.UsageWeek, UsedPercent: 30}}}, nil
}

func TestAccountUsageLive(t *testing.T) {
	e := newAccountsEnv()
	e.homes.existing["/home/u/.fake-alfa"] = true
	lt := &liveTool{fullTool: e.tool}
	e.build(apptest.Source[Tool]{lt}, e.shell)
	ctx := context.Background()
	rows, err := e.ov.Usage(ctx, domain.ToolClaude)
	if err != nil || lt.calls != 0 {
		t.Fatalf("Usage no pregunta en vivo: %v, %d llamadas", err, lt.calls)
	}
	for _, r := range rows {
		if !r.Live || r.Supported || r.Usage != nil {
			t.Errorf("fila en vivo sin preguntar = %+v", r)
		}
	}
	e.ov.ProbeRows(ctx, rows)
	if lt.calls != len(rows) || rows[0].Usage == nil || rows[0].Usage.Windows[0].UsedPercent != 30 {
		t.Fatalf("ProbeRows = %+v (%d llamadas)", rows, lt.calls)
	}
	row, err := e.ov.ProbeUsage(ctx, domain.ToolClaude, "alfa")
	if err != nil || !row.Live || row.Usage == nil || row.Account.Name != "alfa" {
		t.Errorf("ProbeUsage = %+v, %v", row, err)
	}
	if row, err := e.ov.ProbeUsage(ctx, domain.ToolClaude, ""); err != nil || !row.Account.IsMain() {
		t.Errorf("sin nombre, la principal: %+v, %v", row, err)
	}
	if _, err := e.ov.ProbeUsage(ctx, domain.ToolClaude, "nadie"); !errors.Is(err, ErrUnknownAccount) {
		t.Errorf("cuenta desconocida: %v", err)
	}
	lt.err = errFake
	if row, err := e.ov.ProbeUsage(ctx, domain.ToolClaude, "alfa"); err != nil || !errors.Is(row.Err, errFake) {
		t.Errorf("fallo al preguntar: %+v, %v", row, err)
	}
	e.build(apptest.Source[Tool]{e.tool}, e.shell)
	if _, err := e.ov.ProbeUsage(ctx, domain.ToolClaude, "alfa"); !errors.Is(err, ErrUnsupported) {
		t.Errorf("sin UsageProber: %v", err)
	}
}

// bothTool lo apunta en disco y también se le puede preguntar (Claude, Codex).
type bothTool struct {
	*usageTool
	live *liveTool
}

func (b *bothTool) ProbeUsage(ctx context.Context, acc domain.Account) (domain.Usage, error) {
	return b.live.ProbeUsage(ctx, acc)
}

func TestAccountUsageDiskAndLive(t *testing.T) {
	e := newAccountsEnv()
	e.homes.existing["/home/u/.fake-alfa"] = true
	disk := domain.Usage{ReadAt: time.Unix(1000, 0), Windows: []domain.UsageWindow{{Kind: domain.UsageWeek, UsedPercent: 5}}}
	bt := &bothTool{usageTool: &usageTool{fullTool: e.tool, data: map[string]domain.Usage{"default": disk, "alfa": disk}},
		live: &liveTool{fullTool: e.tool}}
	e.build(apptest.Source[Tool]{bt}, e.shell)
	ctx := context.Background()
	rows, err := e.ov.Usage(ctx, domain.ToolClaude)
	if err != nil || bt.live.calls != 0 {
		t.Fatalf("Usage no pregunta en vivo: %v, %d llamadas", err, bt.live.calls)
	}
	for _, r := range rows {
		if r.Live || !r.Probe || !r.Supported {
			t.Errorf("fila de disco que se puede preguntar = %+v", r)
		}
	}
	// --live: lo apuntado puede ir atrasado, así que también se preguntan estas.
	e.ov.ProbeRows(ctx, rows)
	for _, r := range rows {
		if !r.Live || !r.Supported || r.Usage == nil || r.Usage.Windows[0].UsedPercent != 30 {
			t.Errorf("tras preguntar = %+v", r)
		}
	}
	if bt.live.calls != len(rows) {
		t.Errorf("%d llamadas para %d filas", bt.live.calls, len(rows))
	}
}
