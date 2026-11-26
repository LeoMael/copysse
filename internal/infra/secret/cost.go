package secret

import "testing"

// Factores de trabajo de scrypt (2^N) con los que copysse cifra con frase de
// paso. Descifrar acepta hasta MaxWorkFactor.
const (
	// PayloadWorkFactor es el de las cargas: archivos de cuenta (Vault) y la
	// capa interna de una entrega del servidor (2^18, unos 256 MiB; el de age).
	PayloadWorkFactor = 18
	// KeyWorkFactor es el de key.age, la identidad de un espacio del
	// servidor: se abre una vez por equipo y protege todo el espacio (2^20,
	// unos 1 GiB).
	KeyWorkFactor = 20
)

// testWorkFactor es el coste que usan las pruebas (2^10, 1 MiB).
const testWorkFactor = 10

// scryptCost son los factores en uso. Solo cambian en un binario de pruebas
// (CheapScryptForTests): ningún flag ni variable de entorno los toca.
type scryptCost struct{ payload, key int }

var cost = scryptCost{payload: PayloadWorkFactor, key: KeyWorkFactor}

// CheapScryptForTests baja scrypt a 2^10 en este binario para que las
// pruebas no gasten segundos ni cientos de MiB por cifrado. Se llama desde
// TestMain, antes de m.Run. Fuera de `go test` entra en pánico
// (testing.Testing) y archcheck rechaza cualquier uso fuera de un _test.go.
func CheapScryptForTests() {
	if !testing.Testing() {
		panic("secret.CheapScryptForTests solo se puede usar en las pruebas")
	}
	cost = scryptCost{payload: testWorkFactor, key: testWorkFactor + 1}
}
