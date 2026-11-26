package text

import "testing"

// M1: el remoto que viaja en un manifiesto nunca lleva credenciales.
func TestStripRemoteCredentials(t *testing.T) {
	for in, want := range map[string]string{
		"https://x-access-token:ghp_ABC@github.com/org/r.git": "https://github.com/org/r.git",
		"https://ghp_ABC@github.com/org/r.git":                "https://github.com/org/r.git",
		"https://usuario:clave@gitlab.example/g/r":            "https://gitlab.example/g/r",
		"ssh://git@github.com/org/r.git":                      "ssh://github.com/org/r.git",
		"git@github.com:org/r.git":                            "git@github.com:org/r.git",
		"usuario:clave@host:ruta/r.git":                       "host:ruta/r.git",
		"https://github.com/org/r.git":                        "https://github.com/org/r.git",
		"":                                                    "",
	} {
		if got := StripRemoteCredentials(in); got != want {
			t.Errorf("StripRemoteCredentials(%q) = %q, quiero %q", in, got, want)
		}
	}
}
