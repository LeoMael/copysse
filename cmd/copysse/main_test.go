package main

import (
	"os"
	"testing"

	"copysse/internal/infra/secret"
)

// asCLIEnv: con ella, este binario es copysse (para las pruebas que mandan
// señales o matan el proceso).
const asCLIEnv = "COPYSSE_TEST_AS_CLI"

// TestMain baja scrypt en este binario de pruebas (secret.CheapScryptForTests):
// las órdenes se ejecutan dentro del proceso y cifran con frase de paso.
func TestMain(m *testing.M) {
	secret.CheapScryptForTests()
	if os.Getenv(asCLIEnv) != "" {
		main()
		return
	}
	os.Exit(m.Run())
}
