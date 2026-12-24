package main

import (
	"context"
	"errors"
	"fmt"

	"copysse/internal/app"
	"copysse/internal/domain"
)

// extSynopsis son las órdenes de `copysse ext` con sus opciones. Es la única
// fuente: la ayuda de ext y la general (main.go, {{EXTSYNOPSIS}}) la usan.
const extSynopsis = `  copysse ext list   [-t HERRAMIENTA] [--account CUENTA] [--kind TIPO,...]
                     [--project DIR] [--all-info] [--json]
                     inventario de una cuenta (--all-info: también lo que solo se muestra)
  copysse ext diff   [-t HERRAMIENTA,...] [--accounts A,B,... | --all] [--all-tools]
                     [--kind TIPO,...] [--json]
                     matriz: qué tiene cada cuenta (y herramienta) y qué difiere
  copysse ext copy   --from HERR[:CUENTA] --to HERR[:CUENTA]
                     (--kind TIPO,... | --name NOMBRE,... | --all) [--scope account|machine]
                     [--replace] [--with-secrets] [--allow-plugin] [--dry-run] [--codex-agents-dir]
                     [-y] [--accept IDS] [--json]
                     pasa extensiones de una cuenta a otra, o de una herramienta a otra
  copysse ext export --from HERR[:CUENTA] (--kind TIPO,... | --name NOMBRE,... | --all)
                     [--scope account|machine] [--project DIR] [--with-secrets] [--passphrase-stdin]
                     [--with-files TIPO:NOMBRE[/ARCHIVO],...] [-o ARCHIVO] [-y] [--accept IDS] [--json]
                     guarda extensiones en un paquete .copysse
  copysse ext inspect ARCHIVO [TIPO:NOMBRE | NÚMERO] [--file RUTA] [--json]
                     qué trae un paquete y qué ejecuta, sin instalar nada
  copysse ext import ARCHIVO [--to HERR[:CUENTA] | --to :CUENTA] [--kind TIPO,...] [--name NOMBRE,...]
                     [--replace] [--with-secrets] [--allow-plugin] [--passphrase-stdin] [--dry-run]
                     [--codex-agents-dir]
                     [-y] [--accept IDS] [--json]
                     instala las extensiones de un paquete
  copysse ext show   TIPO:NOMBRE [-t HERRAMIENTA] [--account CUENTA] [--file RUTA] [--project DIR]
                     [--scope account|machine] [--json]
                     datos, archivos y contenido
  copysse ext rm     TIPO:NOMBRE... [-t HERRAMIENTA] [--account CUENTA] [--scope account|machine]
                     [--dry-run] [-y] [--accept IDS] [--json]
                     a la papelera (30 días)
  copysse ext trash  list | restore ID... [--damaged] | empty [--older-than 7d] [--dry-run] [--accept trash_empty] [--json]
  copysse ext fav    add TIPO:NOMBRE... | rm TIPO:NOMBRE... | ls [--json]
  copysse ext push   (TIPO:NOMBRE... | --fav | --kind TIPO,... | --all) [--from HERR[:CUENTA]] [--server S]
                     [--space W | --loose [--plain] [--label NOMBRE]] [--scope account|machine] [--replace] [--with-secrets] [--dry-run] [-y] [--accept IDS] [--json]
                     sube extensiones, a un workspace (el último usado, o --space W) o sueltas (--loose)
  copysse ext pull   (TIPO:NOMBRE... | --fav | --all | --list) [--to HERR[:CUENTA]] [--server S]
                     [--space W] [--replace] [--allow-plugin] [--dry-run] [-y] [--accept IDS] [--json]
                     trae extensiones de un workspace
  copysse ext remote ls | show TIPO:NOMBRE[@VERSIÓN] [--file RUTA] | rm TIPO:NOMBRE@VERSIÓN... [--dry-run]
                     [--server S] [--space W] [--accept server_ext_rm] [--json]
                     lo que hay en el servidor, verlo sin instalarlo y borrarlo de allí`

// extUsage es la ayuda de `copysse ext`; extUsageText rellena
// {{EXTTOOLS}}, {{EXTINSTALL}} y {{EXTKINDS}} con el registro.
const extUsage = `copysse ext — ver, comparar, pasar, borrar y llevar al servidor skills, commands, agents y reglas

Uso:
` + extSynopsis + `

TIPO es {{EXTKINDS}}. Una cuenta se escribe HERRAMIENTA o HERRAMIENTA:CUENTA
("default" o sin cuenta = la principal). --name acepta TIPO:NOMBRE (skill:mi-skill)
o solo NOMBRE si das un único --kind.

ext diff sin opciones compara todas las cuentas de la herramienta; con varias herramientas
(-t claude,codex o --all-tools), la principal de cada una (--all: todas sus cuentas).

Herramientas que listan y comparan extensiones: {{EXTTOOLS}}.
Herramientas que las reciben: {{EXTINSTALL}}.

Por defecto no se pisa nada: lo que ya existe y es distinto se conserva (--replace
lo reemplaza dejando un respaldo). Antes de escribir se muestra el plan y se
pregunta: -y acepta las preguntas normales y --dry-run solo muestra lo que se haría. Las
de peligro (runs_code, ext_plugin y with_secrets) nunca las acepta -y: se contestan en la
terminal o se aceptan con --accept id[,id].
Las extensiones de proyecto (<proyecto>/.claude/skills…) solo se listan y se exportan.

Una skill cuya carpeta es también un plugin (una carpeta .claude-plugin, o un .mcp.json,
hooks.json… en su raíz) puede ejecutar código al abrir una sesión, sin usarla: no se instala
sin --allow-plugin.
Mira qué trae un paquete antes de importarlo con ext inspect. Si la misma está en la cuenta
y en el equipo, --scope dice cuál.

Los servidores MCP, los plugins y los hooks todavía no se listan, no se copian y no van al
servidor. Los valores secretos que una extensión guarda aparte (hoy, ninguna de las que se
leen) no viajan: quedan como ${NOMBRE}. Con --with-secrets viajan, y el paquete se cifra con
una frase de paso que se pide en la terminal (sin terminal, por la entrada estándar).
Lo que lleva posibles secretos en sus archivos no se guarda en un paquete (se avisa de que no
está completo) salvo con --with-secrets o, sin abrir los valores secretos, con --with-files
TIPO:NOMBRE (o TIPO:NOMBRE/ARCHIVO); va sin cifrar y se confirma (--accept with_secrets).
Lo que no es tuyo (las skills de la nube, las que trae el producto) no se copia.

Todas admiten --json (un solo objeto; nunca pregunta). Lo que falte por confirmar es el
código 3.
push y pull solo usan tus workspaces: en un grupo serían código de otra persona.
Lo que lleva posibles secretos no se sube sin --with-secrets.

Ejemplos:
  copysse ext list --account trabajo --kind skill
  copysse ext diff --accounts default,trabajo
  copysse ext diff -t claude,codex,agy
  copysse ext copy --from claude --to claude:trabajo --name skill:revisar --dry-run
  copysse ext copy --from claude:trabajo --to codex --kind skill,command
  copysse ext export --from claude --all -o mis-extensiones.copysse
  copysse ext import mis-extensiones.copysse --to claude:trabajo --replace
  copysse ext show skill:revisar --file scripts/check.sh
  copysse ext push skill:revisar --from claude && copysse ext pull --list
`

// extCommands son las acciones de `copysse ext`.
var extCommands = map[string]command{
	"list":    (*cli).cmdExtList,
	"diff":    (*cli).cmdExtDiff,
	"copy":    (*cli).cmdExtCopy,
	"export":  (*cli).cmdExtExport,
	"inspect": (*cli).cmdExtInspect,
	"import":  (*cli).cmdExtImport,
	"show":    (*cli).cmdExtShow,
	"rm":      (*cli).cmdExtRm,
	"trash":   (*cli).cmdExtTrash,
	"fav":     (*cli).cmdExtFav,
	"push":    (*cli).cmdExtPush,
	"pull":    (*cli).cmdExtPull,
	"remote":  (*cli).cmdExtRemote,
}

// cmdExt implementa "copysse ext ...".
func (c *cli) cmdExt(ctx context.Context, args []string) error {
	if len(args) == 0 || isHelp(args[0]) {
		fmt.Fprint(c.out, extUsageText())
		return nil
	}
	cmd, ok := extCommands[args[0]]
	if !ok {
		return c.optionErr("ext", args, fmt.Errorf("acción desconocida: ext %s (mira `copysse ext help`)", args[0]))
	}
	return cmd(c, ctx, args[1:])
}

// accountLister lista las cuentas de una herramienta (app.AccountResolver).
type accountLister interface {
	ListAccounts(ctx context.Context, tool domain.ToolID) ([]domain.Account, error)
}

// extEnv son los casos de uso que necesitan los comandos ext.
type extEnv struct {
	svc      *app.Extensions
	skills   *app.Skills // nil en las pruebas que no los usan
	accounts accountLister
}

// extEnv construye los casos de uso de extensiones (o los de prueba).
func (c *cli) extEnv(ctx context.Context, o wireOpts) (*extEnv, error) {
	if c.extWire != nil {
		return c.extWire(ctx)
	}
	e, err := c.wire(ctx, o)
	if err != nil {
		return nil, err
	}
	return &extEnv{svc: e.extensions, skills: e.skills, accounts: e.resolver}, nil
}

// noPositional rechaza los argumentos sueltos de un comando que no los admite.
func noPositional(pos []string, cmd string) error {
	if len(pos) > 0 {
		return fmt.Errorf("%s no admite argumentos sueltos (%q)", cmd, pos[0])
	}
	return nil
}

// errNeedSelection es el error cuando no se dice qué extensiones.
var errNeedSelection = errors.New("indica qué extensiones: --kind TIPO, --name NOMBRE o --all")
