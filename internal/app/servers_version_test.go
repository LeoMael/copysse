package app

import (
	"strings"
	"testing"
)

func TestCompareCopysse(t *testing.T) {
	cases := []struct {
		remote, local string
		want          CopysseState
	}{
		{"copysse v0.3.1", "v0.4.0", CopysseOutdated},
		{"copysse 0.4.0", "v0.4.0", CopysseCurrent},
		{"v0.4.1", "v0.4.0", CopysseNewer},
		{"v0.10.0", "v0.9.9", CopysseNewer},
		// Compilaciones de desarrollo (git describe).
		{"v0.3.1-5-gabc1234", "v0.4.0", CopysseOutdated},
		{"v0.3.1", "v0.3.1-5-gabc1234", CopysseOutdated},
		{"v0.3.1-5-gabc1234", "v0.3.1", CopysseNewer},
		{"v0.4.0", "v0.3.1-5-gabc1234", CopysseNewer},
		{"v0.3.1-5-gabc1234", "v0.3.1-5-gabc1234", CopysseCurrent},
		{"v0.3.1-5-gabc1234", "v0.3.1-9-gdef5678", CopysseUnknown},
		{"v0.3.1-5-gabc1234-dirty", "v0.3.1-5-gabc1234-dirty", CopysseUnknown},
		{"v0.3.1", "v0.3.1-dirty", CopysseOutdated},
		// Previas.
		{"v0.4.0-rc1", "v0.4.0", CopysseOutdated},
		{"v0.4.0", "v0.4.0-rc1", CopysseNewer},
		{"v0.4.0-rc1", "v0.4.0-rc2", CopysseUnknown},
		{"v0.3.1-5-gabc1234", "v0.4.0-rc1", CopysseUnknown},
		{"v0.4.0-rc1", "v0.3.1-5-gabc1234", CopysseUnknown},
		// Lo que no se entiende nunca es «al día», aunque sea igual.
		{"0.1.0-dev", "0.1.0-dev", CopysseUnknown},
		{"copysse abc1234", "abc1234", CopysseUnknown},
		{"", "v0.4.0", CopysseUnknown},
		{"v0.4.0", "test", CopysseUnknown},
		{"v0.4.0-loquesea", "v0.4.0", CopysseUnknown},
		{"v9999999.0.0", "v0.4.0", CopysseUnknown},
	}
	for _, c := range cases {
		if got := compareCopysse(c.remote, c.local); got != c.want {
			t.Errorf("%q frente a %q: %s, se esperaba %s", c.remote, c.local, got, c.want)
		}
	}
	missing := copysseThere(&ServerFacts{Versions: map[string]string{}}, "v0.4.0")
	if missing.State != CopysseMissing || missing.UpdateWarning() != "" {
		t.Fatalf("%+v", missing)
	}
	mute := copysseThere(&ServerFacts{CopyssePath: "/x/copysse", Versions: map[string]string{}}, "v0.4.0")
	if mute.State != CopysseUnknown || !strings.Contains(mute.UpdateWarning(), "no se sabe") {
		t.Fatalf("%+v", mute)
	}
}
