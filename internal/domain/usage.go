package domain

import "time"

// UsageKind es la ventana de un límite de uso.
type UsageKind string

const (
	UsageFiveHours UsageKind = "5h"    // la ventana de 5 horas
	UsageWeek      UsageKind = "week"  // la semanal
	UsageOther     UsageKind = "other" // otra (Minutes dice cuánto dura)
)

// UsageWindow es un límite de uso de una cuenta: cuánto lleva gastado y
// cuándo se renueva. Lo apunta la propia herramienta; copysse solo lo lee.
type UsageWindow struct {
	Kind UsageKind
	// Scope acota el límite a unos modelos («Opus», «Sonnet»…); "" = todos.
	Scope string
	// Minutes es lo que dura la ventana (0 = no se sabe).
	Minutes int
	// UsedPercent va de 0 a 100.
	UsedPercent float64
	// ResetsAt es cuándo se renueva (cero = no se sabe o aún no empezó).
	ResetsAt time.Time
}

// LeftPercent es lo que queda (de 0 a 100) según el dato apuntado.
func (w UsageWindow) LeftPercent() float64 {
	left := 100 - w.UsedPercent
	switch {
	case left < 0:
		return 0
	case left > 100:
		return 100
	}
	return left
}

// Renewed indica que la ventana ya se renovó después de apuntarse el dato:
// lo gastado que dice ya no cuenta.
func (w UsageWindow) Renewed(now time.Time) bool {
	return !w.ResetsAt.IsZero() && !now.Before(w.ResetsAt)
}

// Usage son los límites de uso de una cuenta tal como la herramienta los
// dejó en disco la última vez que habló con su servidor.
type Usage struct {
	Windows []UsageWindow
	// ReadAt es cuándo los apuntó la herramienta (cero = no se sabe).
	ReadAt time.Time
	// Plan es el plan de la cuenta si la herramienta lo dice ("plus"…).
	Plan string
	// Owner identifica la cuenta en el proveedor (opaco, nunca un secreto):
	// dos carpetas con la misma cuenta comparten límites. "" = no se sabe.
	Owner string
}
