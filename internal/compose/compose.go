// Package compose es la raíz de composición de copysse: el único sitio que
// construye el registro de herramientas, la infraestructura y los casos de
// uso de internal/app. Lo usan la CLI (y su TUI) y la app de escritorio.
//
// El grafo no guarda ningún Confirmer (cada caso de uso lo recibe por
// llamada, ARQUITECTURA.md §6.3), así que la misma construcción sirve a la
// terminal y a la ventana. Lo único que cambia entre entradas es de dónde
// salen las frases de paso y la carga de `auth receive` (Options) y, para la
// app de escritorio, un Auth con otro SecretVault por operación (AuthWith).
package compose

import (
	"time"

	"context"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"

	"copysse/internal/app"
	"copysse/internal/domain"
	"copysse/internal/infra/accountsrepo"
	"copysse/internal/infra/bundle"
	"copysse/internal/infra/filekind"
	"copysse/internal/infra/installer"
	"copysse/internal/infra/launcher"
	"copysse/internal/infra/remote"
	"copysse/internal/infra/scratch"
	"copysse/internal/infra/secret"
	"copysse/internal/infra/secretscan"
	"copysse/internal/infra/secretwrite"
	"copysse/internal/infra/setupmark"
	"copysse/internal/infra/shell"
	"copysse/internal/infra/sys"
	"copysse/internal/infra/transport"
	"copysse/internal/tools"
	"copysse/internal/tools/agy"
	"copysse/internal/tools/claude"
	"copysse/internal/tools/codex"
	"copysse/internal/tools/opencode"
)

// Options ajusta el grafo a la entrada que lo usa. El valor cero sirve: usa
// la entrada y la salida estándar del proceso.
type Options struct {
	// Version es la versión de copysse que se anota en los paquetes.
	Version string
	// TempDir es la carpeta donde se extraen los paquetes ("" = la temporal).
	TempDir string
	// Prompt pide las frases de paso del Vault por defecto (nil = stdin y stderr).
	Prompt *secret.Prompt
	// Stdin es de donde leen `auth receive` y `auth import -` (nil = os.Stdin).
	Stdin io.Reader
	// Stdout recibe la salida del ssh de `auth send` (nil = os.Stdout).
	Stdout io.Writer
	// CLIBeside ofrece en Doctor instalar en ~/.local/bin el `copysse` que
	// está junto al ejecutable (la app de escritorio lo lleva al lado).
	CLIBeside bool
	// Batch (--json): ssh nunca pregunta (BatchMode) y las frases de paso
	// solo llegan por la entrada estándar (PassphraseStdin).
	Batch bool
	// SSHPersist es lo que vive sin uso la conexión con un servidor (0 = 60 s).
	SSHPersist time.Duration
	// PassphraseStdin lee cada frase de paso como una línea de stdin.
	PassphraseStdin bool
}

// Graph son los casos de uso ya construidos y lo que comparten.
type Graph struct {
	Tools      *tools.Registry
	Sessions   *app.Sessions
	Resolver   *app.AccountResolver
	Accounts   *app.Accounts
	ShellSetup *app.ShellSetup
	Creds      *app.Credentials
	Overview   *app.AccountOverview
	Auth       *app.Auth
	Doctor     *app.Doctor
	Setup      *app.Setup
	Files      *app.FileDetector
	Extensions *app.Extensions
	// Skills es ver, papelera, favoritas y servidor de las extensiones.
	Skills  *app.Skills
	Servers *app.Servers
	Hub     *app.Hub
	Team    *app.Team
	// Handoff pasa el trabajo al servidor; HandoffServer es su lado allí.
	Handoff       *app.Handoff
	HandoffServer *app.HandoffServer
	Content       *app.ServerContent // lo guardado en el servidor
	// Workspaces son los del servidor propio; Loose, lo que va fuera de ellos.
	Workspaces *app.Workspaces
	Loose      *app.Loose
	// ServerOverview es el resumen; ServerRuns, usar allí una conversación guardada.
	ServerOverview *app.ServerOverview
	ServerRuns     *app.ServerRuns
	// Chats gestiona las conversaciones de este equipo.
	Chats *app.Chats
	// ServerSessions enseña y para lo que hay abierto en el servidor; Devices es la
	// identidad fija de este equipo.
	ServerSessions *app.ServerSessions
	Devices        *app.Devices
	Prompt         *secret.Prompt
	Shell          domain.Shell

	repo        *accountsrepo.Repo
	authDeps    app.AuthDeps
	extDeps     app.ExtensionsDeps
	serversDeps app.ServersDeps
	hubDeps     app.HubDeps
	ssh         remote.SSH // el de las órdenes del almacén y de los traspasos
	// bundlesAt abre paquetes extrayéndolos en la carpeta que se le dé.
	bundlesAt func(dir string) app.BundleIO
}

// infra son los adaptadores de infraestructura compartidos por los casos de uso.
type infra struct {
	reg    *tools.Registry
	repo   *accountsrepo.Repo
	tokens secret.TokenStore
	sh     *shell.Integration
	fs     installer.Installer
	homes  accountsrepo.Homes
	// Comandos de terminal (ARQUITECTURA.md §6.7): lanzadores de las
	// cuentas, PATH del usuario y, en Windows, directiva de PowerShell.
	launchers *launcher.Installer
	path      app.UserPath
	policy    app.ExecPolicy
}

// New construye el registro de herramientas, la infraestructura y los casos
// de uso. No imprime nada: los avisos del registro de cuentas se piden con
// RegistryWarnings.
func New(o Options) (*Graph, error) {
	in, err := newInfra(o)
	if err != nil {
		return nil, err
	}
	prompt := o.Prompt
	if prompt == nil {
		prompt = &secret.Prompt{}
	}
	g := &Graph{Tools: in.reg, Prompt: prompt, Shell: sys.CurrentShell(), repo: in.repo}
	if err := g.wireAccounts(in); err != nil {
		return nil, err
	}
	if err := g.wireUseCases(in, o); err != nil {
		return nil, err
	}
	if err := g.wireHub(in, o); err != nil {
		return nil, err
	}
	if err := g.wireHandoff(o); err != nil {
		return nil, err
	}
	if err := g.wireChats(in); err != nil {
		return nil, err
	}
	return g, nil
}

// closeWait es lo que Close espera a lo que ya se canceló.
const closeWait = 10 * time.Second

// Close deja el equipo sin nada de este proceso antes de salir: espera a que
// las órdenes canceladas terminen sus programas y borren sus carpetas
// temporales (como mucho closeWait) y cierra las conexiones maestras de ssh
// que usó. La app de escritorio la llama al cerrarse, tras cancelarlo todo;
// la CLI no: así la orden siguiente no vuelve a conectar.
func (g *Graph) Close() {
	for end := time.Now().Add(closeWait); sys.Running()+scratch.Live() > 0 && time.Now().Before(end); {
		time.Sleep(10 * time.Millisecond)
	}
	g.ssh.StopMasters(context.Background())
}

func newInfra(o Options) (*infra, error) {
	in := &infra{tokens: secret.TokenStore{}, path: sys.UserPath{}}
	reg, err := newRegistry(in.tokens)
	if err != nil {
		return nil, err
	}
	in.reg, in.repo = reg, &accountsrepo.Repo{Tools: reg}
	in.sh = shell.NewIntegration(reg, in.tokens)
	in.launchers = &launcher.Installer{Functions: in.sh, Target: launcherTarget(o)}
	in.sh.OwnLauncher = in.launchers.IsLauncher
	if runtime.GOOS == "windows" {
		pol := &shell.CachedExecPolicy{}
		in.policy, in.sh.Policy = pol, pol
	}
	return in, nil
}

// launcherTarget es el copysse al que apuntan los lanzadores: el instalado
// en la carpeta de comandos si existe; si no, esta CLI o, en la app de
// escritorio, la CLI que va a su lado ("" si no hay ninguna).
func launcherTarget(o Options) func() (string, error) {
	return func() (string, error) {
		name := "copysse"
		if runtime.GOOS == "windows" {
			name += ".exe"
		}
		if bin, err := sys.UserBinDir(); err == nil {
			if p := filepath.Join(bin, name); regularFile(p) {
				return p, nil
			}
		}
		self, err := os.Executable()
		if err != nil {
			return "", err
		}
		if !o.CLIBeside {
			return self, nil
		}
		if real, err := filepath.EvalSymlinks(self); err == nil {
			self = real
		}
		if p := filepath.Join(filepath.Dir(self), name); regularFile(p) {
			return p, nil
		}
		return "", nil
	}
}

func regularFile(p string) bool {
	fi, err := os.Stat(p)
	return err == nil && fi.Mode().IsRegular()
}

// wireAccounts construye los servicios de cuentas.
func (g *Graph) wireAccounts(in *infra) (err error) {
	if g.Resolver, err = app.NewAccountResolver(in.reg, in.repo); err != nil {
		return err
	}
	g.Accounts, err = app.NewAccounts(app.AccountsDeps{Tools: in.reg, Resolver: g.Resolver, Repo: in.repo,
		Shell: in.sh, Lister: in.sh, Homes: in.homes, Tokens: in.tokens, FS: in.fs, Launchers: in.launchers, Path: in.path})
	if err != nil {
		return err
	}
	if g.ShellSetup, err = app.NewShellSetup(in.repo, in.sh, in.sh, in.sh); err != nil {
		return err
	}
	g.ShellSetup.WithActivation(in.launchers, in.path)
	if g.Creds, err = app.NewCredentials(in.reg, g.Resolver); err != nil {
		return err
	}
	g.Overview, err = app.NewAccountOverview(in.reg, g.Resolver, in.repo, in.homes)
	return err
}

// wireUseCases construye Sessions, Auth, Files y Doctor.
func (g *Graph) wireUseCases(in *infra, o Options) (err error) {
	b := bundle.IO{Version: o.Version, TempDir: o.TempDir, Hostname: deviceName}
	g.Sessions, err = app.NewSessions(app.SessionsDeps{Tools: in.reg, Accounts: g.Resolver, Bundles: b,
		Output: b, Host: b, FS: in.fs, Secrets: secretscan.Scanner{}})
	if err != nil {
		return err
	}
	g.authDeps = app.AuthDeps{Tools: in.reg, Accounts: g.Resolver, Modes: g.Accounts,
		Tokens: in.tokens, TokenPaths: in.tokens, Files: sys.Files{}, Exists: sys.Files{}, Creator: g.Accounts, Emails: in.repo,
		Hostname:  deviceName,
		Vault:     &secret.Vault{Prompt: g.Prompt, Stdin: o.Stdin},
		Transport: transport.SSH{Stdin: o.Stdin, Stdout: o.Stdout},
		Shell:     in.sh, Launchers: in.launchers, Path: in.path, UserEnv: sys.UserEnv{}, FS: in.fs}
	if g.Auth, err = app.NewAuth(g.authDeps); err != nil {
		return err
	}
	if g.Files, err = app.NewFileDetector(in.reg, filekind.Probe{}); err != nil {
		return err
	}
	g.extDeps = app.ExtensionsDeps{Tools: in.reg, Accounts: g.Resolver, Bundles: b, Output: b, FS: in.fs,
		Vault: &secret.Vault{Prompt: g.Prompt, Stdin: o.Stdin}, Scratch: scratchDir(o.TempDir), Secrets: secretscan.Scanner{SkipExamples: true}}
	g.bundlesAt = func(dir string) app.BundleIO { return bundle.IO{Version: o.Version, TempDir: dir} }
	if g.Extensions, err = app.NewExtensions(g.extDeps); err != nil {
		return err
	}
	g.Doctor, err = app.NewDoctor(app.DoctorDeps{Tools: in.reg, Accounts: g.Resolver, Repo: in.repo, Registry: in.repo,
		TokenPaths: in.tokens, Lister: in.sh, Status: in.sh, RC: in.sh, Files: sys.FilePerms{},
		LookPath: exec.LookPath, Getenv: os.Getenv, Perms: sys.Chmoder{}, CLI: cliSource(o), FS: in.fs,
		Launchers: in.launchers, Path: in.path, Policy: in.policy, Tokens: in.tokens, Modes: g.Accounts, UserEnv: sys.UserEnv{}})
	if err != nil {
		return err
	}
	g.Setup, err = app.NewSetup(g.Doctor, setupmark.Marker{})
	return err
}

// cliSource es la CLI que Doctor puede instalar (nil = ninguna).
func cliSource(o Options) app.CLISource {
	if !o.CLIBeside {
		return nil
	}
	return sys.CLIBeside{}
}

// AuthWith es un Auth igual que g.Auth pero con otro SecretVault (la app de
// escritorio pasa uno con la frase de paso de una sola operación).
func (g *Graph) AuthWith(v app.SecretVault) (*app.Auth, error) {
	d := g.authDeps
	d.Vault = v
	return app.NewAuth(d)
}

// ExtensionsWith es un Extensions igual que g.Extensions pero con otro
// SecretVault (la app de escritorio pasa uno con la frase de paso de una
// sola operación, como AuthWith).
func (g *Graph) ExtensionsWith(v app.SecretVault) (*app.Extensions, error) {
	d := g.extDeps
	d.Vault = v
	return app.NewExtensions(d)
}

// scratchDir crea carpetas temporales privadas (0700) bajo dir ("" = la
// temporal del sistema) para el secreto cifrado de un paquete de extensiones.
func scratchDir(dir string) app.ScratchDir {
	return func() (string, func() error, error) { return scratch.New(dir, "copysse-ext-") }
}

// RegistryWarnings son los avisos de la carga del registro de cuentas
// (entradas omitidas); un fallo al leerlo no es un aviso más.
func (g *Graph) RegistryWarnings(ctx context.Context) []string {
	ws, _ := g.repo.Warnings(ctx)
	return ws
}

// Registry es el registro de herramientas sin el resto del grafo (los
// adaptadores se crean sin E/S): sirve para textos de ayuda y para validar
// -t/--tool antes de construir nada.
func Registry() (*tools.Registry, error) { return newRegistry(secret.TokenStore{}) }

// newRegistry registra los adaptadores de las herramientas. Claude y Codex
// comparten el escritor de secretos (respaldo + 0600 + ACL).
func newRegistry(tokens secret.TokenStore) (*tools.Registry, error) {
	sw := secretwrite.Writer{Backup: sys.NewBackupDir, Hook: secret.RestrictNewFile}
	cl := claude.New(claude.Options{Tokens: tokens, Secrets: sw, StatusTTL: statusTTL})
	return tools.New(cl, codex.New(sw), opencode.New(nil), agy.New())
}

// statusTTL es cuánto se guarda el estado de cada cuenta (`claude auth
// status`): evita repetir subprocesos entre pantallas de la app de
// escritorio, que lo vacía tras cada operación.
const statusTTL = 30 * time.Second

// hostname es el nombre de red de este equipo, si no hay nombre fijo.
func hostname() string {
	h, _ := os.Hostname()
	return h
}
