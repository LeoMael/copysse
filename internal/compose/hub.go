package compose

import (
	"os"
	"os/user"
	"path/filepath"
	"runtime"

	"copysse/internal/app"
	"copysse/internal/domain"
	"copysse/internal/ids"
	"copysse/internal/infra/hub"
	"copysse/internal/infra/hubstate"
	"copysse/internal/infra/remote"
	"copysse/internal/infra/secret"
	"copysse/internal/infra/serverrepo"
	"copysse/internal/infra/sys"
)

// wireHub construye Servers y Hub (docs/SERVIDOR.md §6): el ssh del sistema
// sin pty, con BatchMode en --json y multiplexado fuera de Windows.
func (g *Graph) wireHub(in *infra, o Options) (err error) {
	ssh := remote.SSH{Batch: o.Batch, NoPTY: true, ControlDir: controlDir()}
	client := hub.Client{SSH: ssh}
	store := hubstate.Store{}
	space := secret.Space{}
	phrases := &secret.Passphrases{Prompt: g.Prompt, FromStdin: o.PassphraseStdin, NoPrompt: o.Batch && !o.PassphraseStdin}
	repo := serverrepo.Repo{}
	g.Servers, err = app.NewServers(app.ServersDeps{Repo: repo, Admin: client, Prober: client, Keys: store,
		Cipher: space, Pass: space, Passphrases: phrases, Provisioner: client, SSHKeys: remote.Keys{}})
	if err != nil {
		return err
	}
	g.Hub, err = app.NewHub(app.HubDeps{Servers: repo, Reader: client, Writer: client, Creds: client, Keys: store,
		State: store, Cipher: space, Pass: space, Objects: hub.Objects{Cipher: space}, Logs: hubstate.Logs{},
		Phrases: phrases, Tools: in.reg, Accounts: g.Resolver, Sessions: g.Sessions, Auth: g.Auth, FS: in.fs,
		Projects: sys.Projects{}, Scratch: hubScratch(o.TempDir), Me: me, NewID: ids.NewUUID})
	return err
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

// hubScratch crea carpetas temporales privadas (0700) para los paquetes del
// servidor en este equipo.
func hubScratch(dir string) app.ScratchDir {
	return func() (string, func() error, error) {
		d, err := os.MkdirTemp(dir, "copysse-hub-")
		if err != nil {
			return "", nil, err
		}
		return d, func() error { return os.RemoveAll(d) }, nil
	}
}

// me es quien sube: el usuario y el nombre de este equipo (declarados).
func me() domain.Member {
	name := "yo"
	if u, err := user.Current(); err == nil && u.Username != "" {
		name = filepath.Base(u.Username)
	}
	return domain.Member{Name: name, Device: hostname()}
}
