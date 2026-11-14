package contracttest

import (
	"context"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"testing"
	"time"

	"copysse/internal/app"
	"copysse/internal/domain"
	"copysse/internal/infra/sys"
)

// newSessions construye app.Sessions para las pruebas de ida y vuelta con
// el BundleIO del Fixture. Si ese BundleIO también es OutputChecker o
// LocalHost (infra/bundle lo es) se usa para ambos; si no, se usan los de
// prueba (os.Stat y la carpeta personal real).
func newSessions(t testing.TB, tool app.Tool, accs fixedAccounts, fx Fixture) *app.Sessions {
	t.Helper()
	b := bundlesFor(t, fx)
	var out app.OutputChecker = statOutput{}
	if oc, ok := b.(app.OutputChecker); ok {
		out = oc
	}
	var host app.LocalHost = testHost{}
	if h, ok := b.(app.LocalHost); ok {
		host = h
	}
	svc, err := app.NewSessions(app.SessionsDeps{Tools: singleTool{tool}, Accounts: accs, Bundles: b,
		Output: out, Host: host, FS: backupInstaller{backup: filepath.Join(t.TempDir(), "respaldo")}, Clock: time.Now})
	if err != nil {
		t.Fatalf("NewSessions: %v", err)
	}
	return svc
}

// statOutput es un app.OutputChecker con os.Lstat.
type statOutput struct{}

func (statOutput) Exists(_ context.Context, p string) (bool, error) {
	_, err := os.Lstat(p)
	if errors.Is(err, fs.ErrNotExist) {
		return false, nil
	}
	return err == nil, err
}

// testHost es un app.LocalHost con la carpeta personal real.
type testHost struct{}

func (testHost) HostHome() (string, error)         { return os.UserHomeDir() }
func (testHost) RealPath(p string) (string, error) { return sys.RealPath(p) }

// listIDs lista las sesiones (sin los avisos del catálogo).
func listIDs(ctx context.Context, cat app.SessionCatalog, acc domain.Account, q app.SessionQuery) ([]domain.Session, error) {
	list, _, err := cat.ListSessions(ctx, acc, q)
	return list, err
}
