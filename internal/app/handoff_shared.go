package app

import (
	"fmt"

	"copysse/internal/domain"
)

// Pasar el trabajo a un usuario que no es dedicado (docs/SERVIDOR.md §14):
// se puede, con un aviso y una confirmación normal. Lo decide la marca que
// vio la sonda en el servidor (ServerFacts.Dedicated), nunca el nombre del
// usuario; si no se sabe, cuenta como no dedicado. Que pueda hacerse root
// es otra cosa: lo dice sudoCheck, de peligro.

// serverUser es el usuario con el que correrá el agente, para un mensaje.
func serverUser(f *ServerFacts) string {
	if f.User == "" {
		return "el usuario del servidor"
	}
	return f.User
}

// sharedWarning avisa de lo que podrá leer el agente (nil si es dedicado).
func sharedWarning(f *ServerFacts) []domain.Warning {
	if f.Dedicated {
		return nil
	}
	return []domain.Warning{{Code: domain.HandoffSharedUser, Text: fmt.Sprintf("El agente podrá leer todo lo de este "+
		"usuario (llaves, otros proyectos): %s no consta en el servidor como usuario dedicado de copysse. Para pasar el "+
		"trabajo se recomienda uno dedicado, que no tiene nada más", serverUser(f))}}
}

// sharedAsk es la confirmación normal de correr como ese usuario.
func sharedAsk(pv *HandoffPreview) domain.Confirmation {
	return domain.Confirmation{ID: domain.HandoffSharedUser, Text: fmt.Sprintf("El agente correrá en %s (%s) con un usuario "+
		"que no es dedicado, y podrá leer todo lo de este usuario (llaves, otros proyectos). ¿Seguir?", pv.Server.Name,
		pv.Server.Target)}
}
