package agy

import "copysse/internal/domain"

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
func (t *Tool) LoginGuide(domain.Account) string { return LoginGuide() }

// LoginGuide es el texto de Tool.LoginGuide.
func LoginGuide() string {
	return `Inicio de sesión en Antigravity CLI (agy) sin navegador en el destino

copysse NO puede copiar el login de agy: agy guarda sus credenciales solo en el
llavero del sistema (Secret Service en Linux, Llavero en macOS, Administrador de
credenciales en Windows) y no ofrece exportarlas. Hay que iniciar sesión en el
destino con el flujo manual por URL, que es el oficial para equipos sin navegador.

1. Conéctate al equipo de destino (por ejemplo: ssh usuario@destino) y ejecuta:
       agy
2. Elige iniciar sesión con Google. Como no hay navegador, agy muestra una URL.
   Cópiala entera (si la terminal la corta en varias líneas, únelas).
3. Abre esa URL en otro equipo o en el móvil, con navegador, e inicia sesión con
   la cuenta de Google que quieres usar en el destino.
4. La página muestra un código de autorización. Cópialo y pégalo en la sesión SSH,
   donde agy lo está esperando, y pulsa Enter.
5. Comprueba que entró: agy debe mostrar tu cuenta y aceptar un mensaje.

Notas:
  - En Linux sin escritorio el llavero (Secret Service) puede no estar disponible
    por SSH: sin un servicio de llavero activo y desbloqueado (gnome-keyring,
    KWallet, KeePassXC…) agy podría no guardar la sesión. No está verificado.
  - Para reanudar conversaciones copiadas con copysse usa la MISMA cuenta de Google
    que en el equipo de origen: agy valida la conversación en el servidor.
  - Para cerrar la sesión: dentro de agy, escribe /logout.
  - agy no documenta carpetas alternativas ni varias cuentas: copysse no gestiona
    cuentas de agy.
`
}
