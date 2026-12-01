package app_test

import (
	"context"
	"path/filepath"
	"strings"
	"testing"

	"copysse/internal/app"
	"copysse/internal/domain"
	"copysse/internal/infra/gitsnap"
	"copysse/internal/infra/handoff"
)

// withVersion es el Handoff de A con esa versión aquí y ese copysse allí.
func (hf *handoffFlow) withVersion(here, there string) *app.Handoff {
	f, _ := fakeFacts{}.Probe(context.Background(), domain.Server{})
	f.Versions["copysse"] = "copysse " + there
	h, err := app.NewHandoff(app.HandoffDeps{Hub: hf.a.graph().Hub, Prober: factsOf(*f), Link: hf.link,
		Snapshots: gitsnap.Snapshots{}, Records: handoff.Records{Dir: filepath.Join(hf.a.home, "handoffs")}, Runtimes: fakeRuntimes{},
		Version: here, GOOS: "linux", GOARCH: "amd64", Self: func() (string, error) { return "/x", nil },
		Rand: func() string { return "0001" }})
	mustDo(hf.t, err)
	return h
}

// TestHandoffOldCopysse: un copysse del servidor más antiguo, pero con las
// correcciones de la auditoría, es un aviso en la vista previa; sin ellas (o
// sin poder saberlo) no se pasa el trabajo, diga la versión que diga.
func TestHandoffOldCopysse(t *testing.T) {
	hf := newHandoffFlow(t)
	hf.a.chat(hoID, "x")
	ctx := context.Background()
	req := app.HandoffRequest{Server: "vps", ProjectDir: hf.a.proj, Auth: "none", DryRun: true}
	cases := map[string]struct {
		version  string
		features []string
		refuses  bool
		ok, warn bool
	}{
		"al día":                          {"v0.4.0", domain.HandoffFeatures(), false, true, false},
		"v0.3.1 de verdad":                {"v0.3.1", nil, true, true, true},
		"dice v0.3.1 y no se porta igual": {"v0.3.1", nil, false, false, false},
		"anterior a la auditoría":         {"v0.2.0-9-gabc1234", nil, true, false, false},
		"no dice su versión":              {"0.1.0-dev", nil, true, false, false},
		"de desarrollo con lo que lleva":  {"0.1.0-dev", domain.HandoffFeatures(), false, true, true},
		"más antiguo con lo que lleva":    {"v0.3.9", domain.HandoffFeatures(), false, true, true},
	}
	for name, c := range cases {
		hf.link.refuses = c.refuses
		hf.link.facts = func(f *app.HandoffFacts) { f.Version, f.Features = c.version, c.features }
		hf.a.use()
		res, err := hf.withVersion("v0.4.0", c.version).Start(ctx, req, gate(true))
		if !c.ok {
			var cf *app.CheckFailed
			if !errorsAs(err, &cf) || !strings.Contains(cf.First, domain.MinHandoffVersion) {
				t.Errorf("%s: %v", name, err)
			}
			continue
		}
		if err != nil {
			t.Errorf("%s: %v", name, err)
			continue
		}
		warned := false
		for _, w := range res.Preview.Warnings {
			warned = warned || w.Code == domain.WarnCopysseOutdated
		}
		if warned != c.warn {
			t.Errorf("%s: aviso %v: %+v", name, warned, res.Preview.Warnings)
		}
	}
}

// TestHandoffInstallUpdates: con --install-copysse, un copysse más antiguo se
// actualiza (tras install_copysse); con --dry-run solo se dice.
func TestHandoffInstallUpdates(t *testing.T) {
	hf := newHandoffFlow(t)
	hf.a.chat(hoID, "x")
	ctx := context.Background()
	hf.link.facts = func(f *app.HandoffFacts) { f.Version, f.Features = "v0.2.0", nil }
	h := hf.withVersion("v0.4.0", "v0.2.0")
	req := app.HandoffRequest{Server: "vps", ProjectDir: hf.a.proj, Auth: "none", InstallCopysse: true, DryRun: true}
	hf.a.use()
	res, err := h.Start(ctx, req, gate(true))
	if err != nil {
		t.Fatalf("--dry-run: %v", err)
	}
	for _, w := range res.Preview.Warnings {
		if w.Code == domain.WarnCopysseOutdated {
			t.Fatalf("se va a actualizar: no hace falta avisar (%+v)", w)
		}
	}
	for _, c := range res.Preview.Checks {
		if c.Kind == "copysse" && (c.Level != app.CheckWarn || !strings.Contains(c.Msg, "se actualizará")) {
			t.Fatalf("comprobación: %+v", c)
		}
	}
	req.DryRun = false
	var nc *app.NeedsConfirmation
	if _, err := h.Start(ctx, req, gate(false)); !errorsAs(err, &nc) || nc.Missing[0].ID != app.ConfirmInstallCopysse ||
		!strings.Contains(nc.Missing[0].Text, "copysse.prev") {
		t.Fatalf("sin -y: %v", err)
	}
}

// B6: un copysse que dice ser igual o más nuevo, pero no se comporta como tal,
// se cambia con --install-copysse y su propia confirmación de peligro.
func TestHandoffReplacesLiar(t *testing.T) {
	hf := newHandoffFlow(t)
	hf.a.chat(hoID, "x")
	ctx := context.Background()
	installed := false
	hf.link.refuses = false
	hf.link.facts = func(f *app.HandoffFacts) {
		if f.Version = "v9.9.9"; !installed {
			f.Features = nil
		}
	}
	hf.link.install = func() { installed = true }
	h := hf.withVersion("v0.4.0", "v9.9.9")
	req := app.HandoffRequest{Server: "vps", ProjectDir: hf.a.proj, Auth: "none", InstallCopysse: true, DryRun: true}
	hf.a.use()
	if res, err := h.Start(ctx, req, gate(true)); err != nil || installed {
		t.Fatalf("--dry-run: %+v %v", res, err)
	}
	req.DryRun = false
	var nc *app.NeedsConfirmation
	if _, err := h.Start(ctx, req, gate(true)); !errorsAs(err, &nc) || nc.Missing[0].ID != app.ConfirmReinstallCopysse || !nc.Missing[0].Danger ||
		!strings.Contains(nc.Missing[0].Text, "no se comporta como tal") || installed {
		t.Fatalf("-y no basta: %v", err)
	}
	req.InstallCopysse = false
	var cf *app.CheckFailed
	if _, err := h.Start(ctx, req, gate(true, app.ConfirmReinstallCopysse)); !errorsAs(err, &cf) || installed {
		t.Fatalf("sin --install-copysse: %v", err)
	}
	req.InstallCopysse = true
	if _, err := h.Start(ctx, req, gate(true, app.ConfirmReinstallCopysse)); err != nil || !installed {
		t.Fatalf("cambiarlo: %v", err)
	}
}
