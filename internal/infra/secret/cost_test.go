package secret

import (
	"bytes"
	"io"
	"os"
	"strconv"
	"strings"
	"testing"

	"filippo.io/age/armor"

	"copysse/internal/domain"
)

// startCost es el coste con el que arranca el paquete, antes de que
// TestMain lo baje: el mismo que en un binario normal.
var startCost = cost

func TestMain(m *testing.M) {
	CheapScryptForTests()
	os.Exit(m.Run())
}

// Fuera de las pruebas scrypt sigue en 2^18 para las cargas y en 2^20 para
// key.age, y descifrar acepta justo hasta el de key.age.
func TestProductionWorkFactors(t *testing.T) {
	if PayloadWorkFactor != 18 || KeyWorkFactor != 20 || MaxWorkFactor != KeyWorkFactor {
		t.Fatalf("factores: carga %d, llave %d, máximo %d", PayloadWorkFactor, KeyWorkFactor, MaxWorkFactor)
	}
	if startCost != (scryptCost{payload: PayloadWorkFactor, key: KeyWorkFactor}) {
		t.Fatalf("el paquete arranca con %+v", startCost)
	}
}

// Cada cifrado usa su factor y llega a la cabecera de age: en las pruebas la
// llave lleva uno distinto del de las cargas, así se ve que no se mezclan.
func TestEachSealUsesItsWorkFactor(t *testing.T) {
	enc, err := Encrypt([]byte("hola"), "frase-larga-de-prueba")
	if err != nil {
		t.Fatal(err)
	}
	if got := workFactorOf(t, enc); got != cost.payload {
		t.Errorf("Encrypt: 2^%d, se esperaba 2^%d", got, cost.payload)
	}
	key, err := Space{}.LockKey("AGE-SECRET-KEY-1X", "frase-larga-de-prueba")
	if err != nil {
		t.Fatal(err)
	}
	if got := workFactorOf(t, key); got != cost.key || cost.key == cost.payload {
		t.Errorf("LockKey: 2^%d, se esperaba 2^%d", got, cost.key)
	}
	p := domain.SecretPayload{Format: 1, Tool: domain.ToolClaude, Mode: domain.AuthToken, Data: "sk-ant-oat01-x"}
	inner, err := Space{}.LockDelivery(p, sealFor("d-1"), "frase-de-entrega-1")
	if err != nil {
		t.Fatal(err)
	}
	if got := workFactorOf(t, inner); got != cost.payload {
		t.Errorf("LockDelivery: 2^%d, se esperaba 2^%d", got, cost.payload)
	}
}

// workFactorOf lee el factor de la línea "-> scrypt <sal> <N>" de age.
func workFactorOf(t *testing.T, enc []byte) int {
	t.Helper()
	var src io.Reader = bytes.NewReader(enc)
	if bytes.HasPrefix(enc, []byte(armor.Header)) {
		src = armor.NewReader(bytes.NewReader(enc))
	}
	b, err := io.ReadAll(src)
	if err != nil {
		t.Fatal(err)
	}
	_, rest, ok := bytes.Cut(b, []byte("\n-> scrypt "))
	line, _, _ := bytes.Cut(rest, []byte("\n"))
	f := strings.Fields(string(line))
	if !ok || len(f) != 2 {
		t.Fatalf("sin línea de scrypt: %q", b)
	}
	n, err := strconv.Atoi(f[1])
	if err != nil {
		t.Fatal(err)
	}
	return n
}
