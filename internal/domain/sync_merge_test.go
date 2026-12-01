package domain

import (
	"reflect"
	"testing"
)

func TestMergeSync(t *testing.T) {
	b := func(rev int) *SyncBase { return &SyncBase{Rev: rev} }
	base := SyncState{MaxRev: 3, Chats: map[string]*SyncBase{"a": b(1), "b": b(2), "c": b(3)}, Exts: map[string]map[string]*ExtBase{"p": {"x": {Rev: 1}}}}
	mine := base.Clone()
	mine.MaxRev = 4
	delete(mine.Chats, "a")
	mine.Chats["b"].Object = "o"
	mine.Chats["d"] = b(4)
	if base.Chats["b"].Object != "" {
		t.Fatal("la copia comparte las bases")
	}
	// Nadie más tocó nada.
	if got := MergeSync(base, mine, base); !reflect.DeepEqual(got, mine) {
		t.Errorf("%+v", got)
	}
	// Otra orden subió a, c y e, y una skill, mientras tanto.
	now := base.Clone()
	now.MaxRev = 6
	now.Chats["a"], now.Chats["c"], now.Chats["e"] = b(5), b(6), b(6)
	now.Exts["q"] = map[string]*ExtBase{"y": {Rev: 2}}
	now.Team = &TeamConsent{}
	got := MergeSync(base, mine, now)
	want := SyncState{MaxRev: 6, Chats: map[string]*SyncBase{"a": b(5), "b": {Rev: 2, Object: "o"}, "c": b(6), "d": b(4), "e": b(6)},
		Exts: now.Exts, Team: now.Team}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("%+v", got)
	}
	// Las dos tocaron lo mismo: la revisión más alta.
	mine.Chats["c"] = b(9)
	if got := MergeSync(base, mine, now); got.Chats["c"].Rev != 9 {
		t.Errorf("%+v", got.Chats["c"])
	}
	mine.Chats["c"] = b(5)
	if got := MergeSync(base, mine, now); got.Chats["c"].Rev != 6 {
		t.Errorf("%+v", got.Chats["c"])
	}
	// Lo primero de un espacio, y quitar la última skill de un sitio.
	if got := MergeSync(SyncState{}, mine, SyncState{}); !reflect.DeepEqual(got.Chats, mine.Chats) || !reflect.DeepEqual(got.Exts, mine.Exts) {
		t.Errorf("%+v", got)
	}
	empty := base.Clone()
	delete(empty.Exts["p"], "x")
	if got := MergeSync(base, empty, base); len(got.Exts) != 0 {
		t.Errorf("%+v", got.Exts)
	}
}
