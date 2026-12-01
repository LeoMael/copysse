package app

import (
	"context"

	"copysse/internal/domain"
)

// DeviceStore guarda la identidad de este equipo (infra/device).
type DeviceStore interface {
	// Device es la guardada; la primera vez la crea, sin pisar la que otro
	// proceso creara a la vez.
	Device(ctx context.Context) (domain.Device, error)
	// Rename cambia el nombre; el de antes queda como alias de este equipo.
	Rename(ctx context.Context, name string) (domain.Device, error)
}

// Devices es `copysse device`: el nombre fijo con el que este equipo se
// declara en lo que sube. Se construye con NewDevices.
type Devices struct{ store DeviceStore }

// NewDevices valida la dependencia.
func NewDevices(store DeviceStore) (*Devices, error) {
	if err := requireDeps("Devices", has("Store", store != nil)); err != nil {
		return nil, err
	}
	return &Devices{store: store}, nil
}

// Show es la identidad de este equipo.
func (d *Devices) Show(ctx context.Context) (domain.Device, error) { return d.store.Device(ctx) }

// DeviceRenameResult es el resultado de Rename.
type DeviceRenameResult struct {
	Device   domain.Device
	Previous string // "" si ya se llamaba así
}

// Rename cambia el nombre con el que se declara desde ahora. Lo ya subido no
// cambia.
func (d *Devices) Rename(ctx context.Context, name string) (*DeviceRenameResult, error) {
	if err := domain.ValidDeviceName(name); err != nil {
		return nil, usageError("%v", err)
	}
	old, err := d.store.Device(ctx)
	if err != nil {
		return nil, err
	}
	got, err := d.store.Rename(ctx, name)
	if err != nil {
		return nil, err
	}
	res := &DeviceRenameResult{Device: got}
	if old.Name != got.Name {
		res.Previous = old.Name
	}
	return res, nil
}

// own dice si m, declarado en un servidor, es este equipo: con su nombre de
// ahora, con el que se unió al grupo o con uno que se apuntó aquí (nunca lo que
// diga el servidor). No da permiso para nada por sí solo.
func (h *Hub) own(v *view, m domain.Member) bool {
	me := h.member(v)
	if m.Same(me) || (v.team && v.state.Team != nil && m.Same(v.state.Team.Member)) {
		return true
	}
	return h.d.Device != nil && h.d.Device().Own(me, m)
}

// hasMember dice si este equipo ya está en la lista de miembros del índice.
func (h *Hub) hasMember(v *view, idx *domain.HubIndex) bool {
	for _, m := range idx.Members {
		if h.own(v, m) {
			return true
		}
	}
	return false
}
