package opencode

import "copysse/internal/domain"

// LoginGuide explica cómo iniciar sesión en opencode a mano (o copiar el
// inicio de sesión con copysse). acc no cambia nada: opencode tiene un solo
// almacén de credenciales por usuario.
func (t *Tool) LoginGuide(domain.Account) string {
	return `Inicio de sesión en opencode

opencode guarda sus credenciales (claves de API y OAuth) por proveedor, y puede
tener varias por proveedor con una activa.

Iniciar sesión a mano en este equipo:
  1. Ejecuta: opencode auth login
  2. Elige el proveedor y sigue los pasos (pegar la clave de API o abrir la URL
     de OAuth; sin navegador, abre la URL en otro dispositivo).
  3. Comprueba: opencode auth list

Copiar el inicio de sesión de otro equipo (credenciales en claro dentro de un
archivo cifrado; opencode no pisa las que ya existen):
  copysse auth export --tool opencode --mode creds   (en el origen)
  copysse auth import --tool opencode ARCHIVO        (en el destino)

Varias cuentas del mismo proveedor:
  opencode auth switch PROVEEDOR CREDENCIAL   (ID cred_… o etiqueta)
  opencode auth logout PROVEEDOR CREDENCIAL   (la borra solo en este equipo)
`
}

// ResumeHint es el comando para reanudar la sesión id en opencode.
func ResumeHint(id string) string { return "opencode -s " + id }

// AuthModes (app.AuthModesDescriber) explica el único modo de opencode
// para la ayuda de `copysse auth`.
func (t *Tool) AuthModes() string {
	return `  creds  Copiar mi sesión (por defecto): copia TODAS las credenciales de opencode
         (todos los proveedores) con ` + "`opencode auth export/import`" + `; opencode no
         pisa las que ya existen en el destino. Los dos equipos comparten la sesión de
         las OAuth: si uno se queda fuera, copysse te lo dirá y la vuelves a copiar.
`
}

// ResumeArgs (app.Resumer) es la orden para reanudar la sesión id:
// `<lanzador> -s ID` (present añade el cd a la carpeta del proyecto).
// opencode no necesita variables de entorno.
func (t *Tool) ResumeArgs(acc domain.Account, id string) ([]string, []string) {
	launcher := acc.Launcher()
	if launcher == "" {
		launcher = string(domain.ToolOpenCode)
	}
	return []string{launcher, "-s", id}, nil
}
