package main

import (
	"fmt"
	"strings"
)

// sessionSynopsis son las órdenes de `copysse session` (en la ayuda general
// y en la suya).
const sessionSynopsis = `  copysse session list   [--project DIR | --all] [--account NOMBRE | --all-accounts] [-t HERRAMIENTA]
                         [--open] [--sort used|size|created] [--older-than 90d] [--json]
  copysse session info   ID [--account NOMBRE] [-t HERRAMIENTA] [--json]
  copysse session show   ID [--from N] [--limit N] [--json]   lee el chat (--from -N: los últimos N)
  copysse session rm     ID... [--dry-run] [-y] [--json]      a la papelera (30 días)
  copysse session prune  --older-than 90d [--project DIR | --all] [--all-accounts] [--dry-run] [-y] [--json]
  copysse session trash  list | restore ID [--partial] | empty [--older-than 7d] [--dry-run] [--accept trash_empty] [--json]
  copysse session export [ID...] [--latest] [--project DIR] [-o ARCHIVO]
                         [--with-memory] [--with-checkpoints] [--account NOMBRE]
                         [--share] [-t HERRAMIENTA] [-y] [--accept IDS] [--json]
                         --share: el archivo es para otra persona (tapa lo que copysse reconoce y
                         cuenta posibles secretos; lo que escribas, pegues o salga de comandos
                         viaja tal cual)
  copysse session import ARCHIVO [--cwd DIR] [--account NOMBRE] [-t HERRAMIENTA]
                         [--with-memory] [--with-checkpoints]
                         [--no-rewrite] [--force] [--dry-run] [-y]`

// accountSynopsis son las de `copysse account`.
const accountSynopsis = `  copysse account add    [NOMBRE] [--command HERRAMIENTA-NOMBRE] [--from CUENTA] [-t HERRAMIENTA] [-y]
                         [--copy ELEMENTO,...|none]   (mira copysse account add -h)
                         sin NOMBRE: la siguiente numerada (cuenta 2 = HERRAMIENTA2, 3 = HERRAMIENTA3…)
  copysse account add    --count N [-t HERRAMIENTA] [-y]   las N siguientes numeradas, con una sola confirmación
  copysse account login  [NOMBRE] [-t HERRAMIENTA]  inicia sesión en la cuenta (abre el navegador; sin llave)
  copysse account list   [-t HERRAMIENTA] [--json]  sin -t: las cuentas de todas las herramientas
  copysse account usage  [-t HERRAMIENTA] [--live] [--json]  lo que le queda a cada cuenta (5 h y semana) y
                         cuándo se renueva, según lo último que apuntó la herramienta (puede ir atrasado);
                         --live lo pregunta en vivo a Claude, Codex y Antigravity: lo real, sin gastar turnos
  copysse account remove NOMBRE [--logout] [-t HERRAMIENTA] [-y]
  copysse account use    [NOMBRE] [-t HERRAMIENTA]  el comando de la herramienta a secas abre NOMBRE
                                                    ("default" vuelve a la principal)
  copysse account creds  list|switch|logout ...   credenciales nativas de la herramienta`

const sessionUsage = `copysse session — conversaciones de este equipo: verlas, leerlas, borrarlas y llevarlas en un archivo

Uso:
{{SESSIONSYNOPSIS}}

list enseña las del proyecto (--all, las de todos; --open, las abiertas ahora). Un ID vale entero
o por su principio (8 caracteres). rm y prune las mueven a la papelera de copysse, de donde
«session trash restore» las devuelve; no mueven las abiertas ni las traspasadas, ni la memoria
del proyecto. Si al restaurar hay otra cosa en su sitio no se pisa: con --partial vuelve lo demás
y lo que choca queda al lado, con otro nombre. Lo que lleva más de 30 días en la papelera se borra
al usar rm o prune, o al abrir la app, pasado un día desde que se vio caducado (mirarla no borra
nada; lo incompleto o en conflicto se guarda y se avisa); «trash empty» la vacía ya, para siempre,
y pide --accept trash_empty.

export las guarda en un paquete
.copysse (tar.gz con manifiesto y sha256) e import las instala desde él: la herramienta
sale del paquete y la memoria y los checkpoints de /rewind solo se aplican con
--with-memory / --with-checkpoints. Las opciones de cada una, con -h.

-t/--tool elige la herramienta: {{TOOLS}}.
--account acepta "default" (la principal) o una cuenta creada con "copysse account add".
`

const accountUsage = `copysse account — varias cuentas de la misma herramienta en este equipo

Uso:
{{ACCOUNTSYNOPSIS}}

Cada cuenta extra es una carpeta propia con su función de shell:
{{ACCOUNTS}}
Las opciones de cada orden, con -h. Para llevar el inicio de sesión a otro equipo,
"copysse auth help".

-t/--tool elige la herramienta: {{TOOLS}}.
`

// synopses rellenan lo que comparten la ayuda general y la de cada comando.
func synopses() *strings.Replacer {
	return strings.NewReplacer("{{SESSIONSYNOPSIS}}", sessionSynopsis, "{{ACCOUNTSYNOPSIS}}", accountSynopsis,
		"{{EXTSYNOPSIS}}", extSynopsis, "{{TOOLS}}", toolList(helpRegistry().IDs()), "{{ACCOUNTS}}", accountsHelp())
}

// showHelp escribe la ayuda text con lo que comparte.
func (c *cli) showHelp(text string) error {
	_, err := fmt.Fprint(c.out, synopses().Replace(text))
	return err
}
