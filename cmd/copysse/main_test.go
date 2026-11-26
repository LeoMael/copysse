package main

import (
	"os"
	"testing"

	"copysse/internal/infra/secret"
)

// TestMain baja scrypt en este binario de pruebas (secret.CheapScryptForTests):
// las órdenes se ejecutan dentro del proceso y cifran con frase de paso.
func TestMain(m *testing.M) {
	secret.CheapScryptForTests()
	os.Exit(m.Run())
}
