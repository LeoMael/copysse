package domain

import "testing"

func TestContinues(t *testing.T) {
	line := func(born int, revs ...HubChatRev) *HubChat { return &HubChat{Born: born, Revs: revs} }
	rev := func(n int, obj string) HubChatRev { return HubChatRev{N: n, Object: obj} }
	long := line(3, rev(4, "d"), rev(5, "e"), rev(6, "f"), rev(7, "g"), rev(8, "h")) // ya no se guardan todas
	for name, c := range map[string]struct {
		ch   *HubChat
		base SyncBase
		seen int
		want bool
	}{
		"sin versiones":                {line(0), SyncBase{Rev: 1}, 9, false},
		"mismo objeto":                 {line(0, rev(1, "a")), SyncBase{Rev: 1, Object: "a"}, 9, true},
		"mismo objeto, born posterior": {line(8, rev(1, "a")), SyncBase{Rev: 1, Object: "a"}, 2, true},
		"otro objeto":                  {line(0, rev(1, "b")), SyncBase{Rev: 1, Object: "a"}, 9, false},
		"sin objeto":                   {line(0, rev(1, "b")), SyncBase{Rev: 1}, 9, true},
		"sin objeto, born posterior":   {line(8, rev(1, "b")), SyncBase{Rev: 1}, 2, false},
		"más nueva que el servidor":    {line(0, rev(1, "a")), SyncBase{Rev: 2, Object: "b"}, 9, false},
		"la línea empieza después":     {line(0, rev(5, "e")), SyncBase{Rev: 1, Object: "a"}, 9, false},
		"ya no se guarda":              {long, SyncBase{Rev: 3, Object: "c"}, 3, true},
		"ya no se guarda, posterior":   {long, SyncBase{Rev: 3, Object: "c"}, 2, false},
	} {
		if got := c.ch.Continues(&c.base, c.seen); got != c.want {
			t.Errorf("%s: %v", name, got)
		}
	}
}
