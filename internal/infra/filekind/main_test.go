package filekind

import (
	"os"
	"testing"

	"copysse/internal/infra/secret"
)

// TestMain baja scrypt en este binario de pruebas (secret.CheapScryptForTests).
func TestMain(m *testing.M) {
	secret.CheapScryptForTests()
	os.Exit(m.Run())
}
