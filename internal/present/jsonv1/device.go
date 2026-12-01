package jsonv1

import "copysse/internal/domain"

// DeviceData es `copysse device` y `copysse device rename`.
type DeviceData struct {
	ID        string   `json:"id"`
	Name      string   `json:"name"`
	Aliases   []string `json:"aliases"` // los nombres anteriores, apuntados solo aquí
	CreatedAt string   `json:"created_at"`
	// Previous es el nombre que tenía (solo en rename, si cambió).
	Previous string `json:"previous,omitempty"`
}

// Device traduce la identidad de este equipo.
func Device(d domain.Device, previous string) DeviceData {
	return DeviceData{ID: d.ID, Name: san(d.Name), Aliases: append([]string{}, sanAll(d.Aliases)...), CreatedAt: stamp(d.CreatedAt),
		Previous: san(previous)}
}
