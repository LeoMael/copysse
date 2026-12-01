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
		{"v0.4.0-rc1", "v0.4.0-rc2", CopysseOutdated},
		{"v0.4.0-rc2", "v0.4.0-rc1", CopysseNewer},
		{"v0.4.0-rc10", "v0.4.0-rc9", CopysseNewer},
		{"v0.4.0-rc.2", "v0.4.0-rc1", CopysseNewer},
		{"v0.4.0-beta9", "v0.4.0-rc1", CopysseOutdated},
		{"v0.4.0-rc", "v0.4.0-rc1", CopysseOutdated},
		{"v0.4.0-rc1", "v0.4.0-rc.1", CopysseUnknown},
		{"v0.4.0-rc1", "v0.4.0-rc1", CopysseCurrent},
		// F4: compilaciones de después de una previa, mayúsculas y números largos.
		{"v0.4.0-rc2-3-gabc1234", "v0.4.0-rc1", CopysseNewer},
		{"v0.4.0-rc2-dirty", "v0.4.0-rc1", CopysseNewer},
		{"v0.4.0-RC2", "v0.4.0-rc1", CopysseNewer},
		{"v0.4.0-rc20261201", "v0.4.0-rc1", CopysseNewer},
		{"v0.4.0-rc1-3-gabc1234", "v0.4.0-rc1", CopysseNewer},
		{"v0.4.0-rc1", "v0.4.0-rc1-3-gabc1234", CopysseOutdated},
		{"v0.4.0-rc1-3-gabc1234", "v0.4.0-rc2", CopysseOutdated},
		{"v0.4.0-rc2-3-gabc1234", "v0.4.0", CopysseOutdated},
		{"v0.4.0", "v0.4.0-rc2-3-gabc1234", CopysseNewer},
		{"v0.3.1-rc1-3-gabc1234", "v0.4.0-rc1", CopysseUnknown},
		{"v0.4.0-rc1-3-gabc1234", "v0.4.0-rc1-3-gabc1234", CopysseCurrent},
		{"v0.4.0-rc1-dirty", "v0.4.0-rc1-dirty", CopysseUnknown},
		{"v0.4.0-rc1-3-loquesea", "v0.4.0-rc0", CopysseUnknown},
		{"v0.4.0-RC1", "v0.4.0-rc1", CopysseUnknown},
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

// B10: lo que parece más nuevo, aunque su sufijo no se entienda, cuenta como
// tal (nunca se le sube otro encima); el mínimo exigido no se pasa con él.
func TestSeemsNewer(t *testing.T) {
	for _, c := range []struct {
		remote, local string
		want          CopysseState
	}{
		{"v0.5.0+meta", "v0.4.0", CopysseNewer},
		{"v0.5.0-nightly", "v0.4.0", CopysseNewer},
		{"v0.5.0-nightly.3+x", "v0.4.0-9-gabc1234", CopysseNewer},
		{"v0.5.0-rc1", "v0.4.0-9-gabc1234", CopysseNewer},
		{"v0.4.0-9-gabc1234", "v0.4.0-3-gdef5678", CopysseNewer},
		{"v0.4.0+meta", "v0.4.0-rc1", CopysseNewer},
		{"v0.4.0-rc1-9-gabc1234", "v0.4.0-rc1-3-gdef5678", CopysseNewer},
		{"v0.4.0-rc1-3-gabc1234", "v0.4.0-rc1-9-gdef5678", CopysseUnknown},
		{"v0.5.0", "v0.4.0-nightly", CopysseNewer},
		{"v0.4.0-3-gdef5678", "v0.4.0-9-gabc1234", CopysseUnknown},
		{"v0.4.0-3-gdef5678", "v0.4.0-3-gabc1234", CopysseUnknown},
		{"v0.4.0-nightly", "v0.4.0", CopysseUnknown},
		{"v0.3.1+meta", "v0.4.0", CopysseUnknown},
		{"v0.5.0+meta", "0.1.0-dev", CopysseUnknown},
		{"v0.5.0+meta", "abc1234", CopysseUnknown},
		{"0.1.0-dev", "v0.4.0", CopysseUnknown},
	} {
		there := copysseThere(&ServerFacts{CopyssePath: "/x", Versions: map[string]string{"copysse": c.remote}}, c.local)
		if there.State != c.want || needsUpload(there) != (c.want == CopysseUnknown) {
			t.Errorf("%q frente a %q: %s", c.remote, c.local, there.State)
		}
	}
	if atLeastCopysse("v9.0.0-nightly", "v0.3.1") || atLeastCopysse("v9.0.0+x", "v0.3.1") {
		t.Error("un sufijo que no se entiende no pasa el mínimo")
	}
}
