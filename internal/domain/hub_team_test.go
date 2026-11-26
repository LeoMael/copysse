package domain

import "testing"

func TestTeamNames(t *testing.T) {
	for _, ok := range []string{"acme", "a", "equipo-web-2026", "abcdefghijklmnopqrstuvwx"} {
		if ValidTeamName(ok) != nil {
			t.Errorf("%q debería valer", ok)
		}
	}
	for _, bad := range []string{"", "personal", "Acme", "a_b", "abcdefghijklmnopqrstuvwxy", "a/b", "-x;"} {
		if ValidTeamName(bad) == nil {
			t.Errorf("%q no debería valer", bad)
		}
	}
	if TeamUser("acme") != "copysse-acme" || len(TeamUser("abcdefghijklmnopqrstuvwx")) != 32 {
		t.Fatal("TeamUser")
	}
	if ValidKeyLabel("ana-2") != nil || ValidKeyLabel("Ana") == nil || ValidKeyLabel("-a") == nil || ValidKeyLabel("") == nil {
		t.Fatal("ValidKeyLabel")
	}
	for _, ok := range []string{"mael", "José Ñúñez", "ana.l_2-b"} {
		if ValidMemberName(ok) != nil {
			t.Errorf("%q debería valer", ok)
		}
	}
	for _, bad := range []string{"", " ana", "ana ", "a\nb", "a;b", "ab\x00", "123456789012345678901234567890123"} {
		if ValidMemberName(bad) == nil {
			t.Errorf("%q no debería valer", bad)
		}
	}
	a, b := Member{Name: "ana", Device: "mbp"}, Member{Name: "ana", Device: "pc"}
	if !a.Same(a) || a.Same(b) {
		t.Fatal("Same")
	}
	s := Server{Name: "vps-acme", Target: "copysse-acme@h", Team: "personal"}
	if s.Validate() == nil {
		t.Fatal("un servidor no puede ser del grupo «personal»")
	}
	if SecretTotal([]SecretCount{{Count: 2}, {Count: 3}}) != 5 {
		t.Fatal("SecretTotal")
	}
}
