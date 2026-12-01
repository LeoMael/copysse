package agy

import (
	"copysse/internal/domain"
	"fmt"
)

// ExperimentalWarning es el aviso (domain.WarnExperimental) de toda
// importación de agy.
const ExperimentalWarning = `importar conversaciones de agy es EXPERIMENTAL y no es un mecanismo oficial.
  - copysse solo copia archivos (conversations/<id>.db, brain/<id>/ y annotations/<id>*).
  - Al reanudar, agy consulta al servidor si la conversación sigue existiendo: si no la
    encuentra, o si este equipo usa OTRA cuenta de Google que la del origen, puede fallar,
    empezar una conversación nueva o no mostrar el historial copiado.
  - Usa la MISMA cuenta de Google en los dos equipos y cierra agy antes de importar.
  - Nada de lo existente se pisa sin --force; con --force se respalda antes.
  - Para reanudar: agy --conversation <id> (no agy -c).`

// ResumeHint es el comando para reanudar la conversación id.
func ResumeHint(id string) string { return "agy --conversation " + id }

// ResumeArgs (app.Resumer) es la orden para reanudar la conversación id:
// `<lanzador> --conversation ID` (desde su espacio de trabajo, que pone
// present). agy no necesita variables de entorno.
func (t *Tool) ResumeArgs(acc domain.Account, id string) ([]string, []string) {
	launcher := acc.Launcher()
	if launcher == "" {
		launcher = string(domain.ToolAgy)
	}
	return []string{launcher, "--conversation", id}, nil
}

// LoginGuide (app.LoginGuider) devuelve los pasos para iniciar sesión en agy
// sin navegador (por ejemplo, por SSH). No hay app.AuthProvider: copysse no
// puede copiar el login de agy, que vive solo en el llavero del sistema.
func (t *Tool) LoginGuide(acc domain.Account) string {
	if acc.IsMain() {
		return "La cuenta principal es la sesión nativa de agy. Para usar varias cuentas independientes, crea cuentas adicionales en copysse e inicia sesión en cada una."
	}
	return fmt.Sprintf("Abre `%s` e inicia sesión con la cuenta de Google que quieras asignarle. También puedes usar Iniciar sesión en la app. Requiere agy 1.5.16 o posterior. Cada cuenta guarda sus conversaciones, ajustes y credenciales en su propia carpeta; no usa el llavero compartido. Para salir de esta cuenta escribe /logout dentro de su comando.", acc.Launcher())
}

// LoginGuide es el texto de Tool.LoginGuide.
func LoginGuide() string {
	return `Antigravity CLI: varias cuentas de Google

Requiere agy 1.5.16 o posterior. Crea cuentas en Gestión → Cuentas o con
copysse account add -t agy. Cada comando (agy2, agy3...) abre una cuenta
con su propia carpeta y credenciales. Inicia sesión una vez en cada cuenta,
desde la app o abriendo su comando y siguiendo el enlace de Google.

La cuenta principal conserva la sesión nativa de agy y su llavero.
Las adicionales guardan las credenciales en archivos privados dentro de
su carpeta. /logout en agy2 cierra esa cuenta, no la de agy3.

Para reanudar conversaciones copiadas usa la MISMA cuenta de Google:
agy valida la conversación en el servidor. El traslado de conversaciones
sigue siendo experimental. Copiar credenciales a otro equipo todavía no
está implementado en copysse para agy.
`
}
