// copysse: lleva sesiones, inicios de sesión y cuentas de agentes de
// programación de un equipo a otro (las herramientas son las del registro
// de internal/tools).
//
// Este paquete es una capa fina: lee las opciones, llama a un caso de uso de
// internal/app (construido en wire.go) y muestra el resultado con
// internal/present.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"os"
	"strings"

	"copysse/internal/compose"
	"copysse/internal/infra/launcher"
	"copysse/internal/infra/secret"
	"copysse/internal/infra/text"
)

// Version es la versión de copysse (la fija el Makefile con -ldflags -X).
var Version = "0.1.0-dev"

// usage es la ayuda general; usageText rellena {{TOOLS}} y {{ACCOUNTS}}
// con el registro de herramientas y {{EXTSYNOPSIS}} con extSynopsis.
const usage = `copysse — lleva sesiones, inicios de sesión y cuentas de agentes de programación de un equipo a otro

Uso:
  copysse session list   [--project DIR | --all] [--account NOMBRE] [-t HERRAMIENTA]
  copysse session export [ID...] [--latest] [--project DIR] [-o ARCHIVO]
                         [--with-memory] [--with-checkpoints] [--account NOMBRE]
                         [-t HERRAMIENTA] [-y]
  copysse session import ARCHIVO [--cwd DIR] [--account NOMBRE] [-t HERRAMIENTA]
                         [--with-memory] [--with-checkpoints]
                         [--no-rewrite] [--force] [--dry-run] [-y]

  copysse account add    [NOMBRE] [--command HERRAMIENTA-NOMBRE] [--from CUENTA] [-t HERRAMIENTA] [-y]
                         [--copy ELEMENTO,...|none]   (mira copysse account add -h)
                         sin NOMBRE: la siguiente numerada (cuenta 2 = HERRAMIENTA2, 3 = HERRAMIENTA3…)
  copysse account add    --count N [-t HERRAMIENTA] [-y]   las N siguientes numeradas, con una sola confirmación
  copysse account login  [NOMBRE] [-t HERRAMIENTA]  inicia sesión en la cuenta (abre el navegador; sin llave)
  copysse account list   [-t HERRAMIENTA]           sin -t: las cuentas de todas las herramientas
  copysse account remove NOMBRE [--logout] [-t HERRAMIENTA] [-y]
  copysse account use    [NOMBRE] [-t HERRAMIENTA]  el comando de la herramienta a secas abre NOMBRE
                                                    ("default" vuelve a la principal)
  copysse account creds  list|switch|logout ...   credenciales nativas de la herramienta
  copysse shell-init     [--install] [--rc ARCHIVO] [-y]

  copysse auth ...       inicio de sesión sin web (mira "copysse auth help")

{{EXTSYNOPSIS}}
                         (mira "copysse ext help")

  copysse server ...     tu servidor SSH propio: setup, add, ls, rm, check (mira "copysse server help")
  copysse push / pull    sube y baja conversaciones cifradas (y, con --account, la sesión de una cuenta)
  copysse team ...       grupos en tu servidor: init, join, ls (mira "copysse team help")
  copysse handoff ...    pasar el trabajo al servidor y traerlo de vuelta (mira "copysse handoff help")

  copysse doctor         revisa herramientas, cuentas, permisos, tokens y el shell
  copysse setup          [-y]  prepara el equipo (PATH, comandos, PowerShell…) con una sola confirmación
  copysse ui             [--account NOMBRE] [--project DIR | --all] [-t HERRAMIENTA]
                         interfaz de terminal
  copysse version

-t/--tool elige la herramienta: {{TOOLS}}.
Al importar, la herramienta sale del paquete.

Cada cuenta extra es una carpeta propia con su función de shell:
{{ACCOUNTS}}
--account acepta "default" (la principal) o una cuenta creada con "copysse account add".

Al importar, la memoria del proyecto y los checkpoints de /rewind del paquete
solo se aplican con --with-memory / --with-checkpoints.

Las sesiones se guardan en un paquete .copysse (tar.gz con manifiesto y sha256).
No es un procedimiento oficial de las herramientas: el formato interno puede
cambiar entre versiones.
`

func main() {
	// Multi-call: si se llamó como el lanzador de una cuenta (claude2,
	// claude2.exe) o como `copysse launch CMD -- ARGS`, abre la herramienta
	// (internal/infra/launcher).
	if code, ok := launcher.Main(os.Args); ok {
		os.Exit(code)
	}
	compose.SweepHubScratch()
	os.Exit(newCLI(os.Stdout, os.Stderr).main(os.Args[1:]))
}

// command es un comando de primer nivel.
type command func(c *cli, ctx context.Context, args []string) error

// commands son los comandos de primer nivel.
var commands = map[string]command{
	"version":    (*cli).cmdVersion,
	"session":    (*cli).cmdSession,
	"account":    (*cli).cmdAccount,
	"shell-init": (*cli).cmdShellInit,
	"auth":       (*cli).cmdAuth,
	"ext":        (*cli).cmdExt,
	"doctor":     (*cli).cmdDoctor,
	"setup":      (*cli).cmdSetup,
	"ui":         (*cli).cmdUI,
	"server":     (*cli).cmdServer,
	"push":       (*cli).cmdPush,
	"pull":       (*cli).cmdPull,
	"team":       (*cli).cmdTeam,
	"handoff":    (*cli).cmdHandoff,
}

// main ejecuta el comando con un contexto que se cancela con Ctrl-C o
// SIGTERM y devuelve el código de salida. Una señal no corta el proceso:
// cancela el contexto, el caso de uso termina (o, si ya estaba instalando,
// acaba lo que empezó), se ejecutan los defer (carpetas temporales) y
// entonces se sale con 130.
func (c *cli) main(args []string) int {
	ctx, stop := c.notify(context.Background())
	defer stop()
	return c.exitCode(ctx, c.run(ctx, args))
}

// exitCode traduce el error del comando al código de salida y lo muestra.
func (c *cli) exitCode(ctx context.Context, err error) int {
	var ce *codedError
	if errors.As(err, &ce) {
		if !ce.printed {
			fmt.Fprintln(c.errOut, "error:", sanitizeLines(ce.err.Error()))
		}
		return ce.code
	}
	switch {
	case err == nil || errors.Is(err, flag.ErrHelp):
		return 0
	case errors.Is(err, secret.ErrInterrupted), ctx.Err() != nil:
		fmt.Fprintln(c.errOut, "cancelado")
		return 130
	}
	fmt.Fprintln(c.errOut, "error:", sanitizeLines(err.Error()))
	return 1
}

func (c *cli) run(ctx context.Context, args []string) error {
	if len(args) == 0 || isHelp(args[0]) {
		fmt.Fprint(c.out, usageText())
		return nil
	}
	cmd, ok := commands[args[0]]
	if !ok {
		return fmt.Errorf("comando desconocido: %s (mira `copysse help`)", args[0])
	}
	return cmd(c, ctx, args[1:])
}

func isHelp(s string) bool { return s == "help" || s == "-h" || s == "--help" }

func (c *cli) cmdVersion(context.Context, []string) error {
	fmt.Fprintln(c.out, "copysse", Version)
	return nil
}

// sanitizeLines sanea línea a línea: conserva los saltos de línea de un
// mensaje de varias líneas pero neutraliza secuencias de escape que pudieran
// venir de datos no confiables (paquetes, sesiones).
func sanitizeLines(s string) string {
	lines := strings.Split(s, "\n")
	for i, l := range lines {
		lines[i] = text.Sanitize(l)
	}
	return strings.Join(lines, "\n")
}
