package domain

import "testing"

func TestExtContinues(t *testing.T) {
	x := &HubExt{Born: 3, Revs: []HubExtRev{{N: 3, Object: "a"}, {N: 4, Object: "b"}}}
	for name, c := range map[string]struct {
		b    ExtBase
		seen int
		want bool
	}{
		"la última":               {ExtBase{Rev: 4, Object: "b"}, 4, true},
		"anterior":                {ExtBase{Rev: 3, Object: "a"}, 4, true},
		"mismo número, otra":      {ExtBase{Rev: 3, Object: "z"}, 4, false},
		"más nueva que la última": {ExtBase{Rev: 9, Object: "b"}, 9, false},
		"de una línea borrada":    {ExtBase{Rev: 1, Object: "v"}, 2, false},
	} {
		if got := x.Continues(&c.b, c.seen); got != c.want {
			t.Errorf("%s: %v", name, got)
		}
	}
	full := &HubExt{Born: 2}
	for n := 2; n < 10; n++ {
		full.AddRev(HubExtRev{N: n, Object: string(rune('a' + n)), Size: 1})
	}
	if len(full.Revs) != KeepChatRevs || full.StoredSize() != KeepChatRevs {
		t.Fatalf("%+v", full.Revs)
	}
	if !full.Continues(&ExtBase{Rev: 3, Object: "?"}, 5) || full.Continues(&ExtBase{Rev: 1, Object: "?"}, 1) {
		t.Error("con la versión ya borrada decide born")
	}
	var none *HubExt
	if none.Head() != nil || none.Rev(1) != nil || none.Continues(&ExtBase{}, 0) {
		t.Error("nil")
	}
}

func TestExtIndexObjects(t *testing.T) {
	x := &HubIndex{Exts: map[string]*HubExt{"k": {Revs: []HubExtRev{{Object: "o", Size: 7}}}, "vacía": {}}}
	if !x.Objects()["o"] || x.ObjectSizes()["o"] != 7 || len(x.SortedExts()) != 1 {
		t.Fatalf("%v %v", x.Objects(), x.ObjectSizes())
	}
}
