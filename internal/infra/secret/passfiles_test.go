package secret

import (
	"bytes"
	"errors"
	"strings"
	"testing"

	"copysse/internal/app"
)

func TestPassFiles(t *testing.T) {
	const pass = "tres palabras 9 sueltas"
	var enc, out bytes.Buffer
	plain := strings.Repeat("datos ", 50000)
	if err := (PassFiles{}).SealWithPass(strings.NewReader(plain), &enc, pass); err != nil {
		t.Fatal(err)
	}
	if err := (PassFiles{}).OpenWithPass(bytes.NewReader(enc.Bytes()), &out, pass); err != nil || out.String() != plain {
		t.Fatalf("abrir: %v", err)
	}
	for _, bad := range []string{"", "otra frase 8 distinta"} {
		out.Reset()
		if err := (PassFiles{}).OpenWithPass(bytes.NewReader(enc.Bytes()), &out, bad); !errors.Is(err, app.ErrWrongPassphrase) || out.Len() != 0 {
			t.Errorf("%q: %v", bad, err)
		}
	}
	broken := bytes.Clone(enc.Bytes())
	broken[len(broken)-1] ^= 1
	if err := (PassFiles{}).OpenWithPass(bytes.NewReader(broken), &out, pass); !errors.Is(err, app.ErrIntegrity) {
		t.Errorf("cambiado: %v", err)
	}
	if err := (PassFiles{}).OpenWithPass(strings.NewReader("no es age"), &out, pass); !errors.Is(err, app.ErrIntegrity) {
		t.Errorf("otra cosa: %v", err)
	}
	if err := (PassFiles{}).SealWithPass(strings.NewReader("x"), &enc, "corta"); err == nil {
		t.Error("una frase débil no vale")
	}
}
