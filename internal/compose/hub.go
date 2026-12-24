package compose

import (
	"os"
	"path/filepath"
	"runtime"
	"time"

	"copysse/internal/app"
	"copysse/internal/ids"
	"copysse/internal/infra/askpass"
	"copysse/internal/infra/extstore"
	"copysse/internal/infra/handoff"
	"copysse/internal/infra/hub"
	"copysse/internal/infra/hubstate"
	"copysse/internal/infra/remote"
	"copysse/internal/infra/scratch"
	"copysse/internal/infra/secret"
	"copysse/internal/infra/secretscan"
	"copysse/internal/infra/serverrepo"
	"copysse/internal/infra/sys"
	"copysse/internal/tools/agy"
)

// wireHub construye Servers y Hub (docs/SERVIDOR.md §6): el ssh del sistema
// sin pty, con BatchMode en --json y multiplexado fuera de Windows.
func (g *Graph) wireHub(in *infra, o Options) (err error) {
	g.ssh = remote.SSH{Batch: o.Batch, NoPTY: true, ControlDir: controlDir(), Masters: &remote.Masters{},
		Offers: &remote.Offers{}, Persist: o.SSHPersist}
	ssh := g.ssh
	client := hub.Client{SSH: ssh, LockWait: hubLockWait()}
	store := hubstate.Store{}
	space := secret.Space{}
	phrases := &secret.Passphrases{Prompt: g.Prompt, FromStdin: o.PassphraseStdin, NoPrompt: o.Batch && !o.PassphraseStdin}
	repo := serverrepo.Repo{}
	g.serversDeps = app.ServersDeps{Repo: repo, Admin: client, Prober: client, Keys: store, Me: me, Version: o.Version,
		Cipher: space, Pass: space, Passphrases: phrases, Provisioner: client, SSHKeys: remote.Keys{}, TeamKeys: client,
		Passwords: ssh, Conns: ssh, Hosts: ssh, KeyList: remote.Keys{}, KeyInstall: client, TerminalSSH: !o.Batch,
		Upload: &app.CopysseUpload{Link: handoff.Link{SSH: ssh}, Audit: handoff.Link{SSH: ssh}, Self: uploadBinary(o), GOOS: runtime.GOOS, GOARCH: runtime.GOARCH,
			Version: o.Version}}
	g.hubDeps = app.HubDeps{Servers: repo, Reader: client, Writer: client, Creds: client, Keys: store,
		State: store, Cipher: space, Pass: space, Objects: hub.Objects{Cipher: space, Pass: secret.PassFiles{}}, Logs: hubstate.Logs{},
		Phrases: phrases, Tools: in.reg, Accounts: g.Resolver, Sessions: g.Sessions, Auth: g.Auth, FS: in.fs,
		Projects: sys.Projects{}, Scratch: hubScratch(o.TempDir), Secrets: secretscan.Scanner{}, Me: me, Device: thisDevice,
		NewID: ids.NewUUID, Memo: store, Spaces: client}
	g.Servers, g.Hub, err = g.HubWith(phrases)
	if err != nil {
		return err
	}
	if g.Skills, err = g.SkillsWith(g.Extensions); err != nil {
		return err
	}
	if g.Team, err = g.TeamWith(phrases); err != nil {
		return err
	}
	return g.wireWorkspaces()
}

// SkillsWith es un Skills igual que g.Skills pero con otro Extensions (el de
// una sola operación: ExtensionsWith).
func (g *Graph) SkillsWith(e *app.Extensions) (*app.Skills, error) {
	return app.NewSkills(app.SkillsDeps{Ext: e, Hub: g.Hub, Admin: g.serversDeps.Admin, Trash: extstore.Trash{},
		Favorites: extstore.Favorites{}, Secrets: secretscan.Scanner{SkipExamples: true}, Bundles: g.bundlesAt})
}

// TeamWith es un Team igual que g.Team pero con otras frases de paso (como
// HubWith, para la app de escritorio).
func (g *Graph) TeamWith(p app.Passphrases) (*app.Team, error) {
	_, h, err := g.HubWith(p)
	if err != nil {
		return nil, err
	}
	return app.NewTeam(app.TeamDeps{Hub: h, Admin: g.serversDeps.Admin})
}

// lockWait es la espera al candado del almacén. Vacía (siempre, salvo en las
// pruebas de punta a punta, que la acortan al compilar con
// -ldflags "-X copysse/internal/compose.lockWait=1s") = hub.DefaultLockWait.
// No es una opción ni una variable de entorno.
var lockWait string

func hubLockWait() time.Duration {
	d, err := time.ParseDuration(lockWait)
	if err != nil || d < time.Second {
		return 0
	}
	return d
}

// HubWith son un Servers y un Hub iguales que g.Servers y g.Hub pero con
// otras frases de paso (la app de escritorio pasa las de una sola
// operación, que llegan de sus campos de contraseña; como AuthWith).
func (g *Graph) HubWith(p app.Passphrases) (*app.Servers, *app.Hub, error) {
	sd, hd := g.serversDeps, g.hubDeps
	sd.Passphrases, hd.Phrases = p, p
	h, err := app.NewHub(hd)
	if err != nil {
		return nil, nil, err
	}
	sd.Members = h
	srv, err := app.NewServers(sd)
	if err != nil {
		return nil, nil, err
	}
	return srv, h, nil
}

// controlDir es la carpeta privada de los sockets de ssh ("" = sin
// multiplexar: Windows, o una ruta demasiado larga para un socket Unix).
func controlDir() string {
	if runtime.GOOS == "windows" {
		return ""
	}
	base := os.Getenv("XDG_RUNTIME_DIR")
	if base == "" || !filepath.IsAbs(base) {
		d, err := sys.StateDir()
		if err != nil {
			return ""
		}
		base = d
	}
	dir := filepath.Join(base, "copysse-ssh")
	if len(dir)+42 > 100 || os.MkdirAll(dir, 0o700) != nil || os.Chmod(dir, 0o700) != nil {
		return ""
	}
	return dir
}

// hubScratchPrefix es el de las carpetas temporales de los paquetes del
// servidor (en claro mientras se cifran o se instalan).
const hubScratchPrefix = "copysse-hub-"

// staleScratch y staleHub: una carpeta temporal sin candado (un disco sin
// candados) o, solo las copysse-hub-, sin la marca de copysse (de una versión
// anterior, que ya las barría así) y sin cambios en este tiempo es de un
// copysse que ya no sigue.
const (
	staleScratch = 24 * time.Hour
	staleHub     = time.Hour
)

// SweepScratch borra las carpetas temporales (del servidor, de importar, de
// extensiones…) que dejó un copysse que no pudo borrarlas (SIGKILL, un
// corte): las de este usuario en la carpeta temporal que creó copysse
// (infra/scratch) y cuyo proceso ya no existe, sin seguir enlaces. La llaman
// la CLI y la app de escritorio al arrancar.
func SweepScratch() {
	rule := func(prefix string, unmarked time.Duration) scratch.Rule {
		return scratch.Rule{Prefix: prefix, MaxAge: staleScratch, Unmarked: unmarked, Mine: sys.OwnedByMe}
	}
	scratch.Sweep(os.TempDir(), time.Now(), rule(hubScratchPrefix, staleHub), rule("copysse-import-", 0),
		rule("copysse-ext-import-", 0), rule("copysse-ext-", 0), rule("copysse-ignorados-", 0),
		rule(agy.UsageScratchPrefix, 0), rule(askpass.ScratchPrefix, 0))
	if d := controlDir(); d != "" {
		scratch.Sweep(d, time.Now(), rule(askpass.ScratchPrefix, 0))
	}
}

// hubScratch crea carpetas temporales privadas (0700) para los paquetes del
// servidor en este equipo.
func hubScratch(dir string) app.ScratchDir {
	return func() (string, func() error, error) { return scratch.New(dir, hubScratchPrefix) }
}
