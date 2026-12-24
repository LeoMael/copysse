package domain

import "testing"

func TestParseCodes(t *testing.T) {
	for in, want := range map[string]string{"7K3Q-9VXM-2TAB": "7K3Q-9VXM-2TAB", " 7k3q 9vxm2tab ": "7K3Q-9VXM-2TAB", "OIL0-1111-2222": "0110-1111-2222",
		"7K3Q-9VXM-2TA": "", "7K3Q-9VXM-2TAU": "", "": "", "7K3Q-9VXM-2TAB-7": "", "ñK3Q-9VXM-2TA": "", "7K3Q\n9VXM2TAB": ""} {
		if got, ok := ParsePairCode(in); got != want || ok != (want != "") {
			t.Errorf("%q: %q %v", in, got, ok)
		}
	}
	const code = "7K3Q9VXM2TAB7K3Q9VXM2TABZZ"
	if got, ok := ParseRecoveryCode("7k3q9-vxm2t-ab7k3-q9vxm-2tabz-z"); !ok || got != code {
		t.Errorf("recuperación: %q", got)
	}
	if _, ok := ParseRecoveryCode("una frase cualquiera 12345"); ok {
		t.Error("una frase no es un código")
	}
}
