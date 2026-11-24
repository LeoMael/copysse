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
                     [--project DIR] [--all-info]
                     inventario de una cuenta (--all-info: también lo que solo se muestra)
  copysse ext diff   [-t HERRAMIENTA,...] [--accounts A,B,... | --all] [--all-tools]
                     [--kind TIPO,...]
                     matriz: qué tiene cada cuenta (y herramienta) y qué difiere
  copysse ext copy   --from HERR[:CUENTA] --to HERR[:CUENTA]
                     (--kind TIPO,... | --name NOMBRE,... | --all)
                     [--replace] [--with-secrets] [--dry-run] [--codex-agents-dir] [-y]
                     pasa extensiones de una cuenta a otra, o de una herramienta a otra
  copysse ext export --from HERR[:CUENTA] (--kind TIPO,... | --name NOMBRE,... | --all)
                     [--project DIR] [--with-secrets] [-o ARCHIVO] [-y]
                     guarda extensiones en un paquete .copysse
  copysse ext import ARCHIVO [--to HERR[:CUENTA] | --to :CUENTA] [--kind TIPO,...] [--name NOMBRE,...]
                     [--replace] [--with-secrets] [--dry-run] [--codex-agents-dir] [-y]
                     instala las extensiones de un paquete`

// extUsage es la ayuda de `copysse ext`; extUsageText rellena
// {{EXTTOOLS}}, {{EXTINSTALL}} y {{EXTKINDS}} con el registro.
const extUsage = `copysse ext — ver, comparar y pasar skills, commands, agents y reglas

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
pregunta; -y acepta sin preguntar y --dry-run solo muestra lo que se haría.
Las extensiones de proyecto (<proyecto>/.claude/skills…) solo se listan y se exportan.

Los valores secretos de una extensión (tokens de un servidor MCP, por ejemplo) no
viajan: quedan como ${NOMBRE}. Con --with-secrets viajan, y el paquete se cifra con
una frase de paso que se pide en la terminal (sin terminal, por la entrada estándar).
Lo que no es tuyo (skills de plugins, de la nube, las que trae el producto) no se copia.

Ejemplos:
  copysse ext list --account trabajo --kind skill
  copysse ext diff --accounts default,trabajo
  copysse ext diff -t claude,codex,agy
  copysse ext copy --from claude --to claude:trabajo --name skill:revisar --dry-run
  copysse ext copy --from claude:trabajo --to codex --kind skill,command
  copysse ext export --from claude --all -o mis-extensiones.copysse
  copysse ext import mis-extensiones.copysse --to claude:trabajo --replace
`

// extCommands son las acciones de `copysse ext`.
var extCommands = map[string]command{
	"list":   (*cli).cmdExtList,
	"diff":   (*cli).cmdExtDiff,
	"copy":   (*cli).cmdExtCopy,
	"export": (*cli).cmdExtExport,
	"import": (*cli).cmdExtImport,
}

// cmdExt implementa "copysse ext ...".
func (c *cli) cmdExt(ctx context.Context, args []string) error {
	if len(args) == 0 || isHelp(args[0]) {
		fmt.Fprint(c.out, extUsageText())
		return nil
	}
	cmd, ok := extCommands[args[0]]
	if !ok {
		return fmt.Errorf("acción desconocida: ext %s (mira `copysse ext help`)", args[0])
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
	return &extEnv{svc: e.extensions, accounts: e.resolver}, nil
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
