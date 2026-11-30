package app

import (
	"context"
	"errors"
	"strings"
	"testing"

	"copysse/internal/domain"
)

func gShaOf(c string) string { return strings.Repeat(c, 64) }

// rmIndex: dos chats que comparten un objeto y un id con dos herramientas.
func rmIndex() *domain.HubIndex {
	mk := func(tool domain.ToolID, id string, objs ...string) *domain.HubChat {
		ch := &domain.HubChat{Tool: tool, ID: id, Author: domain.Member{Name: "mael", Device: "pc"}}
		for i, o := range objs {
			ch.AddRev(domain.HubChatRev{N: i + 1, Object: gShaOf(o), Size: int64(10 * (i + 1)), By: ch.Author})
		}
		return ch
	}
	idx := newIndex("acme")
	const x, y = "0a1b2c3d-4e5f-4a6b-8c7d-9e0f1a2b3c4d", "0a1b2c3d-ffff-4a6b-8c7d-9e0f1a2b3c4d"
	for _, ch := range []*domain.HubChat{mk(domain.ToolClaude, x, "a", "b"), mk(domain.ToolCodex, x, "c"), mk(domain.ToolClaude, y, "b", "d")} {
		idx.Chats[domain.ChatKey(ch.Tool, ch.ID)] = ch
	}
	return idx
}

// TestWithoutChats: no se borra un objeto que nombra otro chat, ni nada si
// el chat cambió o ya no está.
func TestWithoutChats(t *testing.T) {
	idx := rmIndex()
	chats := findStored(idx, "claude:0a1b2c3d-4e5f-4a6b-8c7d-9e0f1a2b3c4d")
	if len(chats) != 1 {
		t.Fatalf("por clave: %v", chats)
	}
	next, drop, err := withoutChats(idx, chats)
	if err != nil || len(next.Chats) != 2 || len(idx.Chats) != 3 || len(drop) != 1 || objectOf(drop[0]) != gShaOf("a") {
		t.Fatalf("%v %v", drop, err)
	}
	if n := chats[0].StoredSize(); n != 30 {
		t.Fatalf("tamaño: %d", n)
	}
	if _, _, err := withoutChats(next, chats); !errors.Is(err, ErrChatChanged) {
		t.Fatalf("ya no está: %v", err)
	}
	moved := rmIndex()
	moved.Chats[domain.ChatKey(chats[0].Tool, chats[0].ID)].AddRev(domain.HubChatRev{N: 3, Object: gShaOf("e")})
	if _, _, err := withoutChats(moved, chats); !errors.Is(err, ErrChatChanged) {
		t.Fatalf("cambió: %v", err)
	}
}

// TestOneStored: un id con dos herramientas o el principio de dos ids es
// ambiguo; el texto de la app no nombra la CLI.
func TestOneStored(t *testing.T) {
	v := &view{srv: domain.Server{Name: "vps"}, space: "acme", team: true, index: rmIndex()}
	for _, ref := range []string{"0a1b2c3d", "0a1b2c3d-4e5f-4a6b-8c7d-9e0f1a2b3c4d", "nada", "", "0a1b"} {
		_, err := oneStored(v, ref)
		var he *HintError
		if !errors.Is(err, ErrUsage) || !errors.As(err, &he) || strings.Contains(he.Base, "copysse") {
			t.Errorf("%q: %v", ref, err)
		}
	}
	if ch, err := oneStored(v, "0a1b2c3d-ff"); err != nil || ch.ID[9:13] != "ffff" {
		t.Fatalf("principio único: %v %v", ch, err)
	}
}

// TestMine (B5): lo declarado solo quita permiso. Hace falta que la última
// versión la subiera este equipo según su estado y que nada diga ser de otro.
func TestMine(t *testing.T) {
	h := &Hub{d: HubDeps{Me: func() domain.Member { return domain.Member{Name: "x"} }, Secrets: noSecrets{}}}
	me := domain.Member{Name: "mael", Device: "pc"}
	ch := rmIndex().Chats["claude:0a1b2c3d-4e5f-4a6b-8c7d-9e0f1a2b3c4d"]
	key := domain.ChatKey(ch.Tool, ch.ID)
	v := &view{space: "acme", team: true, state: domain.SyncState{Chats: map[string]*domain.SyncBase{},
		Team: &domain.TeamConsent{Member: me}}}
	if err := h.mine(v, ch); !errors.Is(err, ErrNotMine) || !strings.Contains(err.Error(), "dice ser tuya") {
		t.Fatalf("dice ser mía, pero no la subió este equipo: %v", err)
	}
	v.state.Chats[key] = &domain.SyncBase{Rev: 2, Mine: true}
	if err := h.mine(v, ch); err != nil {
		t.Fatalf("mía: %v", err)
	}
	v.state.Chats[key].Rev = 1
	if err := h.mine(v, ch); !errors.Is(err, ErrNotMine) {
		t.Fatalf("otro subió después: %v", err)
	}
	v.state.Chats[key].Rev = 2
	ch.Author = domain.Member{Name: "ana", Device: "mbp"}
	if err := h.mine(v, ch); !errors.Is(err, ErrNotMine) || !strings.Contains(err.Error(), "ana@mbp") {
		t.Fatalf("la creó otra persona: %v", err)
	}
	ch.Author, ch.Revs[0].By = me, domain.Member{Name: "mael", Device: "laptop"}
	if err := h.mine(v, ch); !errors.Is(err, ErrNotMine) {
		t.Fatalf("con una versión de otro equipo: %v", err)
	}
	v.team = false
	if err := h.mine(v, ch); err != nil {
		t.Fatalf("en el espacio personal: %v", err)
	}
}

type noSecrets struct{}

func (noSecrets) ScanSecrets(context.Context, []ExportEntry) ([]domain.SecretCount, error) {
	return nil, nil
}
func (noSecrets) Redact(s string) string { return s }

// TestCheckIndex (H2): los números de versión y los tamaños imposibles son un
// fallo de integridad; un born imposible no cuenta.
func TestCheckIndex(t *testing.T) {
	key := rmIndex().SortedKeys()[0]
	for name, edit := range map[string]func(*domain.HubChat){
		"versión 0":          func(ch *domain.HubChat) { ch.Revs[0].N = 0 },
		"versión negativa":   func(ch *domain.HubChat) { ch.Revs[0].N = -3 },
		"versión enorme":     func(ch *domain.HubChat) { ch.Revs[1].N = 1 << 62 },
		"versiones al revés": func(ch *domain.HubChat) { ch.Revs[0].N, ch.Revs[1].N = 2, 1 },
		"versión repetida":   func(ch *domain.HubChat) { ch.Revs[1].N = ch.Revs[0].N },
		"tamaño negativo":    func(ch *domain.HubChat) { ch.Revs[0].Size = -1 },
		"registro negativo":  func(ch *domain.HubChat) { ch.Revs[0].LogSize = -1 },
	} {
		idx := rmIndex()
		idx.Rev = 7
		edit(idx.Chats[key])
		if err := checkIndex(idx); !errors.Is(err, ErrIntegrity) {
			t.Errorf("%s: %v", name, err)
		}
	}
	for born, want := range map[int]int{0: 0, 7: 7, 8: 0, 1 << 40: 0, -1: 0} {
		idx := rmIndex()
		idx.Rev, idx.Chats[key].Born = 7, born
		if err := checkIndex(idx); err != nil || idx.Chats[key].Born != want {
			t.Errorf("born %d: %d %v", born, idx.Chats[key].Born, err)
		}
	}
}

// TestDropStaleBases: se olvida la base de lo que ya no está y de lo que se
// volvió a subir sin que este equipo mirara; las demás (a las que se les
// anota el objeto) y las ramas sin subir se quedan.
func TestDropStaleBases(t *testing.T) {
	idx := rmIndex()
	keys := idx.SortedKeys()
	idx.Chats[keys[0]].Born = 8 // se subió después de la última mirada (7)
	idx.Chats[keys[1]].Born = 7
	v := &view{index: idx, state: domain.SyncState{MaxRev: 7, Chats: map[string]*domain.SyncBase{
		keys[0]: {Rev: 2}, keys[1]: {Rev: 1}, keys[2]: {Rev: 1}, "claude:borrado": {Rev: 3},
		"claude:rama": {Parent: &domain.ChatParent{ID: "x"}}}}}
	dropStaleBases(v)
	if len(v.state.Chats) != 3 || v.state.Chats[keys[0]] != nil || v.state.Chats["claude:borrado"] != nil ||
		v.state.Chats[keys[1]].Object != idx.Chats[keys[1]].Revs[0].Object {
		t.Fatalf("bases: %v", v.state.Chats)
	}
	// Con el objeto anotado, otra línea con el mismo número no vale.
	idx.Chats[keys[1]].Revs[0].Object = gShaOf("f")
	dropStaleBases(v)
	if v.state.Chats[keys[1]] != nil {
		t.Fatal("la misma versión con otro objeto es otra línea")
	}
	forgetBases(v, []*domain.HubChat{{Tool: "claude", ID: "rama", Parent: &domain.ChatParent{ID: "x"}}})
	if b := v.state.Chats["claude:rama"]; b == nil || b.Rev != 0 || b.Parent == nil {
		t.Fatalf("en el espacio personal se recuerda de quién es rama: %+v", b)
	}
	v.team = true
	forgetBases(v, []*domain.HubChat{{Tool: "claude", ID: "rama", Parent: &domain.ChatParent{ID: "x"}}})
	if v.state.Chats["claude:rama"] != nil {
		t.Fatal("en un grupo, no")
	}
}
