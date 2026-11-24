package extkit

import (
	"reflect"
	"testing"
)

func TestIsEnvRef(t *testing.T) {
	cases := map[string]bool{
		"${TOKEN}": true, "${_a1}": true, "${TOKEN:-x}": false, "x${TOKEN}": false, "${TOKEN}x": false,
		"$TOKEN": false, "${}": false, "${1A}": false, "": false, "${A B}": false, "${A}${B}": false,
	}
	for in, want := range cases {
		if got := IsEnvRef(in); got != want {
			t.Errorf("IsEnvRef(%q) = %v, se esperaba %v", in, got, want)
		}
	}
}

func TestExtractRefs(t *testing.T) {
	cases := []struct {
		in   string
		want []string
	}{
		{"sin variables", nil},
		{"Bearer ${TOKEN}", []string{"TOKEN"}},
		{"${A}/${B:-def}/${A}", []string{"A", "B"}},
		{"$A ${ no } ${1x}", nil},
		{"https://h/?k=${KEY}&u=${USER:-}", []string{"KEY", "USER"}},
	}
	for _, c := range cases {
		if got := ExtractRefs(c.in); !reflect.DeepEqual(got, c.want) {
			t.Errorf("ExtractRefs(%q) = %v, se esperaba %v", c.in, got, c.want)
		}
	}
}

func TestEnvName(t *testing.T) {
	cases := map[string]string{
		"API_KEY": "API_KEY", "x-api-key": "X_API_KEY", "Authorization": "AUTHORIZATION",
		"1token": "_1TOKEN", "a.b c": "A_B_C", "---": "VALUE", "": "VALUE", "ñ": "VALUE",
	}
	for in, want := range cases {
		if got := EnvName(in); got != want {
			t.Errorf("EnvName(%q) = %q, se esperaba %q", in, got, want)
		}
	}
}

func TestRedact(t *testing.T) {
	in := map[string]string{
		"API_KEY":       "sk-secreto",
		"HOME_DIR":      "${HOME}",
		"Authorization": "Bearer abc",
		"vacío":         "",
		"a-b":           "v1",
		"a_b":           "v2",
	}
	out, replaced := Redact(in)
	want := map[string]string{
		"API_KEY": "${API_KEY}", "HOME_DIR": "${HOME}", "Authorization": "${AUTHORIZATION}",
		"vacío": "", "a-b": "${A_B}", "a_b": "${A_B_2}",
	}
	if !reflect.DeepEqual(out, want) {
		t.Errorf("Redact = %v, se esperaba %v", out, want)
	}
	if in["API_KEY"] != "sk-secreto" {
		t.Error("Redact modificó la entrada")
	}
	names := map[string]string{}
	for _, r := range replaced {
		names[r.Name] = r.Value
	}
	wantRep := map[string]string{"API_KEY": "sk-secreto", "AUTHORIZATION": "Bearer abc", "A_B": "v1", "A_B_2": "v2"}
	if !reflect.DeepEqual(names, wantRep) {
		t.Errorf("sustituidos = %v, se esperaba %v", names, wantRep)
	}
	if replaced[0].Name > replaced[len(replaced)-1].Name {
		t.Error("los sustituidos deben ir ordenados por nombre")
	}
}

func TestRedactNilAndNoSecrets(t *testing.T) {
	out, rep := Redact(nil)
	if len(out) != 0 || len(rep) != 0 {
		t.Errorf("Redact(nil) = %v, %v", out, rep)
	}
	out, rep = Redact(map[string]string{"A": "${X}"})
	if out["A"] != "${X}" || rep != nil {
		t.Errorf("una referencia existente no se sustituye: %v %v", out, rep)
	}
}
