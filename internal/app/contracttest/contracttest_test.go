package contracttest

import (
	"testing"

	"copysse/internal/app"
	"copysse/internal/domain"
)

func TestFakeToolPassesContract(t *testing.T) {
	TestAll(t, newFake(""))
}

func TestExtraToolPassesContract(t *testing.T) {
	newTool := func(t testing.TB) (app.Tool, domain.Account, Fixture) {
		tool, acc, fx := newFake("")(t)
		return &extraTool{fake: tool.(*fakeTool)}, acc, fx
	}
	caps := app.Capabilities(&extraTool{})
	if !caps.NativeImport || !caps.Credentials {
		t.Fatalf("capacidades = %+v", caps)
	}
	TestAll(t, newTool)
}

// Un adaptador defectuoso debe suspender: las comprobaciones se ejecutan con
// un registrador en vez del *testing.T real y se mira si anotó fallos.
func TestContractDetectsDefects(t *testing.T) {
	cases := []struct {
		broken string
		check  func(testing.TB, app.Tool, domain.Account, Fixture)
	}{
		{"unsorted", checkCatalog},
		{"export-writes", checkExporter},
		{"import-outside", checkImporter},
		{"export-both", checkExporter},
		{"move-outside", checkImporter},
		{"native-writes", checkNativeImporter},
		{"cred-empty", checkCredentials},
		{"status-writes", checkAuth},
		{"status-leaks", checkAuth},
		{"export-leaks", checkAuth},
		{"import-accepts", checkAuth},
		{"import-raw-error", checkAuth},
		{"defaults-extra", checkProvisioner},
		{"provision-outside", checkProvisioner},
		{"provision-unknown", checkProvisioner},
		{"plan-writes", checkImportDeclined},
		{"log-outside", checkHub},
		{"log-unknown", checkHub},
		{"fork-touches", checkFork},
		{"fork-missing", checkFork},
	}
	for _, c := range cases {
		t.Run(c.broken, func(t *testing.T) {
			tool, acc, fx := newFake(c.broken)(t)
			if c.broken == "native-writes" || c.broken == "cred-empty" {
				tool = &extraTool{fake: tool.(*fakeTool)}
			}
			out := Record(t, func(tb testing.TB) { c.check(tb, tool, acc, fx) })
			if !out.Failed() {
				t.Errorf("la prueba de contrato no detectó el defecto %q", c.broken)
			}
		})
	}
}
