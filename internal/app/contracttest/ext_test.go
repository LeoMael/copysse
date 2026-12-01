package contracttest

import (
	"testing"

	"copysse/internal/app"
	"copysse/internal/domain"
)

func TestExtFakePassesContract(t *testing.T) {
	TestExtensions(t, newExtFake(""))
}

// Un adaptador de extensiones defectuoso debe suspender.
func TestExtContractDetectsDefects(t *testing.T) {
	cases := []struct {
		broken string
		check  func(testing.TB, app.Tool, domain.Account, ExtFixture)
	}{
		{"list-writes", checkExtCatalog},
		{"list-badkey", checkExtCatalog},
		{"list-scope", checkExtCatalog},
		{"list-synced-files", checkExtCatalog},
		{"list-info-default", checkExtCatalog},
		{"read-writes", checkExtReader},
		{"read-ephemeral", checkExtReader},
		{"read-scope", checkExtReader},
		{"read-missing-ok", checkExtReader},
		{"list-hash", checkExtReader},
		{"plan-writes", checkExtWriter},
		{"plan-unvalidated", checkExtWriter},
		{"plan-outside", checkExtWriter},
		{"plan-reads-disk", checkExtWriter},
		{"plan-duplicate", checkExtWriter},
		{"plan-no-summary", checkExtWriter},
		{"plan-no-confirm", checkExtWriter},
		{"plan-no-secret-warn", checkExtWriter},
	}
	for _, c := range cases {
		t.Run(c.broken, func(t *testing.T) {
			tool, acc, fx := newExtFake(c.broken)(t)
			out := Record(t, func(tb testing.TB) { c.check(tb, tool, acc, fx) })
			if !out.Failed() {
				t.Errorf("la prueba de contrato no detectó el defecto %q", c.broken)
			}
		})
	}
}

// El Fixture sin extensiones o sin destino se omite en vez de fallar.
func TestExtContractSkips(t *testing.T) {
	tool, acc, fx := newExtFake("")(t)
	fx.Keys = nil
	if out := Record(t, func(tb testing.TB) { checkExtReader(tb, tool, acc, fx) }); out.Skipped == "" {
		t.Error("sin Keys debería omitirse")
	}
	tool, acc, fx = newExtFake("")(t)
	fx.NewTarget = nil
	if out := Record(t, func(tb testing.TB) { checkExtWriter(tb, tool, acc, fx) }); out.Skipped == "" {
		t.Error("sin NewTarget debería omitirse")
	}
}
