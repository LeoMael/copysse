package opencode

import (
	"copysse/internal/app"
	"copysse/internal/domain"
)

var _ app.RevokeGuider = (*Tool)(nil)

// RevokeGuide (app.RevokeGuider) explica cómo cerrar credenciales de opencode
// en este equipo. acc no cambia nada: opencode tiene un solo almacén de
// credenciales por usuario.
func (t *Tool) RevokeGuide(domain.Account) string {
	return `Cerrar sesión y revocar (opencode)

En este equipo:
  opencode auth list                          (mira proveedores y credenciales)
  opencode auth logout PROVEEDOR CREDENCIAL   (ID cred_… o etiqueta)
  Borra esa credencial solo en este equipo; las copias de otros equipos siguen
  funcionando.

Credenciales copiadas con copysse (--mode creds): las OAuth comparten el refresh
token con el equipo de origen, así que cerrar o renovar en uno puede dejar al
otro sin sesión. Una clave de API copiada sigue valiendo en los dos equipos
hasta que la revoques.

En el servidor: copysse no revoca nada. Una clave de API se revoca en la
consola del proveedor que la emitió; para OAuth, revisa la configuración de
seguridad de tu cuenta en ese proveedor.

Archivos exportados (.copysse-auth): están cifrados, pero equivalen a una
contraseña. Bórralos del USB y no reutilices la frase de paso.
`
}
