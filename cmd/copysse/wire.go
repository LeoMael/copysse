package main

import (
	"context"

	"copysse/internal/app"
	"copysse/internal/compose"
	"copysse/internal/domain"
	"copysse/internal/infra/secret"
	"copysse/internal/present"
	"copysse/internal/tools"
)

// env es el grafo de dependencias de un comando. Lo construye
// internal/compose (la raíz de composición compartida con la app de
// escritorio); wire solo le pasa las entradas y salidas de la CLI.
type env struct {
	tools      *tools.Registry
	sessions   *app.Sessions
	resolver   *app.AccountResolver
	accounts   *app.Accounts
	shellSetup *app.ShellSetup
	creds      *app.Credentials
	overview   *app.AccountOverview
	auth       *app.Auth
	doctor     *app.Doctor
	setup      *app.Setup
	extensions *app.Extensions
	skills     *app.Skills
	servers    *app.Servers
	hub        *app.Hub
	team       *app.Team
	handoff    *app.Handoff
	// content es lo que hay en el servidor (server show, server chat rm).
	content *app.ServerContent
	// workspaces son los del servidor; loose, lo que va fuera de ellos, y
	// summary, su resumen.
	workspaces *app.Workspaces
	loose      *app.Loose
	summary    *app.ServerOverview
	runs       *app.ServerRuns // server run
	// serverSessions es lo que hay abierto en el servidor; devices, la
	// identidad fija de este equipo.
	serverSessions *app.ServerSessions
	devices        *app.Devices
	// chats gestiona las conversaciones de este equipo.
	chats *app.Chats
	// handoffServer es el lado del servidor (las órdenes ocultas).
	handoffServer *app.HandoffServer
	prompt        *secret.Prompt
	shell         domain.Shell
}

// wireOpts ajusta el grafo a cada comando.
type wireOpts struct {
	tempDir string // carpeta donde se extraen los paquetes ("" = la temporal)
	quiet   bool   // no imprimir los avisos del registro (TUI, doctor: los muestran ellos)
	batch   bool   // --json: ssh sin preguntas y frases solo por stdin
	stdin   bool   // --passphrase-stdin
}

// wire construye el grafo con compose. Sin quiet, muestra una vez en errOut
// los avisos del registro de cuentas (entradas omitidas).
func (c *cli) wire(ctx context.Context, o wireOpts) (*env, error) {
	g, err := compose.New(compose.Options{Version: Version, TempDir: o.tempDir,
		Prompt: &secret.Prompt{In: c.promptIn, Out: c.promptOut}, Stdin: c.stdin, Stdout: c.out,
		Batch: o.batch, PassphraseStdin: o.stdin})
	if err != nil {
		return nil, err
	}
	if !o.quiet {
		printLines(c.errOut, present.RegistryWarnings(g.RegistryWarnings(ctx)))
	}
	return &env{tools: g.Tools, sessions: g.Sessions, resolver: g.Resolver, accounts: g.Accounts,
		shellSetup: g.ShellSetup, creds: g.Creds, overview: g.Overview, auth: g.Auth, doctor: g.Doctor, setup: g.Setup,
		extensions: g.Extensions, skills: g.Skills, servers: g.Servers, hub: g.Hub, team: g.Team, handoff: g.Handoff, handoffServer: g.HandoffServer, content: g.Content,
		workspaces: g.Workspaces, loose: g.Loose, summary: g.ServerOverview, runs: g.ServerRuns,
		serverSessions: g.ServerSessions, devices: g.Devices, chats: g.Chats,
		prompt: g.Prompt, shell: g.Shell}, nil
}

// runDoctor ejecuta las comprobaciones y devuelve el informe (líneas
// tipadas) y cuántas fallaron.
func (e *env) runDoctor(ctx context.Context, rc string) (present.Lines, int, error) {
	rep, err := e.doctor.Run(ctx, rc)
	if err != nil {
		return nil, 0, err
	}
	return present.Doctor(rep), rep.Failures(), nil
}
