package app

import (
	"context"
	"errors"
	"testing"

	"copysse/internal/domain"
)

// TestMineAlias: un nombre anterior de este equipo, apuntado aquí, cuenta como
// suyo, pero no da permiso: hace falta que la última versión la subiera este
// equipo según su propio estado.
func TestMineAlias(t *testing.T) {
	dev := domain.Device{Name: "fijo", Aliases: []string{"pc", "DA-B6-C7-8E-B2-08"}}
	h := &Hub{d: HubDeps{Me: func() domain.Member { return domain.Member{Name: "mael", Device: dev.Name} }, Secrets: noSecrets{},
		Device: func() domain.Device { return dev }}}
	ch := rmIndex().Chats["claude:0a1b2c3d-4e5f-4a6b-8c7d-9e0f1a2b3c4d"] // subida por mael@pc
	key := domain.ChatKey(ch.Tool, ch.ID)
	v := &view{space: "acme", team: true, state: domain.SyncState{Chats: map[string]*domain.SyncBase{}}}
	if err := h.mine(v, ch); !errors.Is(err, ErrNotMine) {
		t.Fatalf("el alias solo no da permiso: %v", err)
	}
	v.state.Chats[key] = &domain.SyncBase{Rev: ch.Head().N}
	if err := h.mine(v, ch); !errors.Is(err, ErrNotMine) {
		t.Fatalf("sin SyncBase.Mine tampoco: %v", err)
	}
	v.state.Chats[key].Mine = true
	if err := h.mine(v, ch); err != nil {
		t.Fatalf("suya con el nombre de antes: %v", err)
	}
	dev.Aliases = nil
	if err := h.mine(v, ch); !errors.Is(err, ErrNotMine) {
		t.Fatalf("un nombre que no consta aquí es de otro equipo: %v", err)
	}
	// El nombre de otra persona, aunque el equipo coincida, no es suyo.
	dev.Aliases = []string{"pc"}
	ch.Author = domain.Member{Name: "ana", Device: "pc"}
	if err := h.mine(v, ch); !errors.Is(err, ErrNotMine) {
		t.Fatalf("otra persona: %v", err)
	}
}

func TestMemberDevice(t *testing.T) {
	dev := domain.Device{Name: "fijo", Aliases: []string{"fedora"}}
	h := &Hub{d: HubDeps{Me: func() domain.Member { return domain.Member{Name: "mael", Device: dev.Name} }, Device: func() domain.Device { return dev }}}
	v := &view{team: true, state: domain.SyncState{Team: &domain.TeamConsent{Member: domain.Member{Name: "Mael L", Device: "fedora"}}}}
	if m := h.member(v); m.Name != "Mael L" || m.Device != "fijo" {
		t.Fatalf("en un grupo, el nombre declarado y el equipo fijo: %+v", m)
	}
	for m, want := range map[domain.Member]bool{{Name: "Mael L", Device: "fedora"}: true, {Name: "Mael L", Device: "fijo"}: true,
		{Name: "Mael L", Device: "otro"}: false, {Name: "mael", Device: "fijo"}: false} {
		if got := h.hasMember(v, &domain.HubIndex{Members: []domain.Member{m}}); got != want {
			t.Errorf("%+v: %v", m, got)
		}
	}
}

// F5: quien viene de una versión anterior con un nombre de fábrica no se repite
// en su espacio personal; en un grupo, «fedora» lo puede tener otro.
func TestMemberFactoryName(t *testing.T) {
	dev := domain.Device{ID: "1a2b3c4d-0000-4000-8000-000000000000", Name: "fedora-1a2b"}
	h := &Hub{d: HubDeps{Me: func() domain.Member { return domain.Member{Name: "mael", Device: dev.Name} }, Device: func() domain.Device { return dev }}}
	team := &view{team: true, state: domain.SyncState{Team: &domain.TeamConsent{Member: domain.Member{Name: "mael", Device: "fedora-1a2b"}}}}
	for _, c := range []struct {
		v    *view
		m    domain.Member
		want bool
	}{
		{&view{}, domain.Member{Name: "mael", Device: "fedora"}, true},
		{&view{}, domain.Member{Name: "ana", Device: "fedora"}, false},
		{&view{}, domain.Member{Name: "mael", Device: "ubuntu"}, false},
		{&view{}, domain.Member{Name: "mael"}, false},
		{team, domain.Member{Name: "mael", Device: "fedora"}, false},
		{team, domain.Member{Name: "mael", Device: "fedora-1a2b"}, true},
	} {
		if got := h.hasMember(c.v, &domain.HubIndex{Members: []domain.Member{c.m}}); got != c.want {
			t.Errorf("grupo %v, %+v: %v", c.v.team, c.m, got)
		}
	}
}

type memDevices struct{ d domain.Device }

func (m *memDevices) Device(context.Context) (domain.Device, error) { return m.d, nil }
func (m *memDevices) Rename(_ context.Context, n string) (domain.Device, error) {
	m.d = m.d.Renamed(n)
	return m.d, nil
}

func TestDevices(t *testing.T) {
	ctx := context.Background()
	if _, err := NewDevices(nil); !errors.Is(err, ErrMisconfig) {
		t.Fatal(err)
	}
	ds, _ := NewDevices(&memDevices{d: domain.Device{Name: "a"}})
	if _, err := ds.Rename(ctx, "x@y"); !errors.Is(err, ErrUsage) {
		t.Fatal(err)
	}
	if r, err := ds.Rename(ctx, "b"); err != nil || r.Previous != "a" || !r.Device.Known("a") {
		t.Fatalf("%+v %v", r, err)
	}
	if r, err := ds.Rename(ctx, "b"); err != nil || r.Previous != "" {
		t.Fatalf("el mismo: %+v %v", r, err)
	}
	if d, err := ds.Show(ctx); err != nil || d.Name != "b" {
		t.Fatalf("%+v %v", d, err)
	}
}
