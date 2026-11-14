package ids

import (
	"regexp"
	"testing"
)

var (
	refAny   = regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`)
	refLower = regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$`)
)

func TestValidUUID(t *testing.T) {
	cases := []string{
		"", "0d5f1c4e-8a1b-4c2d-9e3f-0123456789ab", "0D5F1C4E-8A1B-4C2D-9E3F-0123456789AB",
		"0d5f1c4e-8a1b-4c2d-9e3f-0123456789aB", "0d5f1c4e-8a1b-4c2d-9e3f-0123456789a",
		"0d5f1c4e-8a1b-4c2d-9e3f-0123456789abc", "0d5f1c4e8a1b-4c2d-9e3f-0123456789abc",
		"0d5f1c4e-8a1b-4c2d-9e3f-0123456789ag", "../5f1c4e-8a1b-4c2d-9e3f-0123456789ab",
		"0d5f1c4e-8a1b-4c2d-9e3f-0123456789ab\n", "0d5f1c4e_8a1b_4c2d_9e3f_0123456789ab",
		"ñd5f1c4e-8a1b-4c2d-9e3f-0123456789a",
	}
	for _, c := range cases {
		if got, want := ValidUUID(c), refAny.MatchString(c); got != want {
			t.Errorf("ValidUUID(%q) = %v, want %v", c, got, want)
		}
		if got, want := ValidLowerUUID(c), refLower.MatchString(c); got != want {
			t.Errorf("ValidLowerUUID(%q) = %v, want %v", c, got, want)
		}
	}
}

func FuzzValidUUID(f *testing.F) {
	f.Add("0d5f1c4e-8a1b-4c2d-9e3f-0123456789ab")
	f.Add("0D5F1C4E-8A1B-4C2D-9E3F-0123456789AB")
	f.Fuzz(func(t *testing.T, s string) {
		if ValidUUID(s) != refAny.MatchString(s) || ValidLowerUUID(s) != refLower.MatchString(s) {
			t.Fatalf("difiere de la expresión regular para %q", s)
		}
	})
}
