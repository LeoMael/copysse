package app_test

import (
	"os"
	"testing"

	"copysse/internal/infra/secret"
)

// TestMain baja scrypt en este binario de pruebas (secret.CheapScryptForTests):
// los flujos de extremo a extremo cifran con frase de paso muchas veces.
func TestMain(m *testing.M) {
	secret.CheapScryptForTests()
	os.Exit(m.Run())
}
