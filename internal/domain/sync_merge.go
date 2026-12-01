package domain

import (
	"maps"
	"reflect"
)

// Clone es una copia que no comparte nada con s.
func (s SyncState) Clone() SyncState {
	out := s
	out.Chats = cloneBases(s.Chats)
	if s.Team != nil {
		team := *s.Team
		out.Team = &team
	}
	out.Exts = nil
	for place, bases := range s.Exts {
		if out.Exts == nil {
			out.Exts = map[string]map[string]*ExtBase{}
		}
		out.Exts[place] = cloneBases(bases)
	}
	return out
}

func cloneBases[T any](m map[string]*T) map[string]*T {
	out := make(map[string]*T, len(m))
	for k, v := range m {
		if v != nil {
			c := *v
			v = &c
		}
		out[k] = v
	}
	return out
}

// MergeSync es now (lo guardado ahora) con lo que cambió quien lo leyó como
// base y lo dejó en mine: otra orden pudo anotar algo entre medias, y no se
// pisa. Si las dos tocaron lo mismo vale la revisión más alta, y quitar algo no
// deshace lo que la otra anotó.
func MergeSync(base, mine, now SyncState) SyncState {
	out := now.Clone()
	out.MaxRev = max(now.MaxRev, mine.MaxRev)
	out.Chats = mergeBases(base.Chats, mine.Chats, out.Chats, func(b *SyncBase) int { return b.Rev })
	if !reflect.DeepEqual(base.Team, mine.Team) {
		out.Team = mine.Clone().Team
	}
	places := maps.Clone(base.Exts)
	if places == nil {
		places = map[string]map[string]*ExtBase{}
	}
	maps.Copy(places, mine.Exts)
	for place := range places {
		got := mergeBases(base.Exts[place], mine.Exts[place], out.Exts[place], func(b *ExtBase) int { return b.Rev })
		switch {
		case len(got) == 0:
			delete(out.Exts, place)
		case out.Exts == nil:
			out.Exts = map[string]map[string]*ExtBase{place: got}
		default:
			out.Exts[place] = got
		}
	}
	return out
}

func mergeBases[T any](base, mine, now map[string]*T, rev func(*T) int) map[string]*T {
	out := cloneBases(now)
	keys := maps.Clone(base)
	if keys == nil {
		keys = map[string]*T{}
	}
	maps.Copy(keys, mine)
	for k := range keys {
		m, n := mine[k], out[k]
		if reflect.DeepEqual(base[k], m) {
			continue // aquí no cambió
		}
		other := !reflect.DeepEqual(base[k], n)
		switch {
		case m == nil && !other:
			delete(out, k)
		case m == nil, other && n != nil && rev(n) > rev(m):
		default:
			c := *m
			out[k] = &c
		}
	}
	return out
}
