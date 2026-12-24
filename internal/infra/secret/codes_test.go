package secret

import (
	"testing"

	"copysse/internal/domain"
)

func TestCodes(t *testing.T) {
	seen := map[string]bool{}
	for range 200 {
		p, err := Codes{}.PairCode()
		if err != nil || len(p) != 14 || p[4] != '-' || p[9] != '-' {
			t.Fatalf("emparejar: %q %v", p, err)
		}
		r, err := Codes{}.RecoveryCode()
		if err != nil || len(r) != domain.RecoveryCodeLen {
			t.Fatalf("recuperación: %q %v", r, err)
		}
		for _, c := range []string{p, r} {
			if seen[c] || CheckNewPassphrase(c) != nil {
				t.Fatalf("%q repetido o no vale como frase", c)
			}
			seen[c] = true
		}
	}
}
