package compose

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"time"

	"copysse/internal/app"
	"copysse/internal/infra/gitsnap"
	"copysse/internal/infra/handoff"
	"copysse/internal/infra/hub"
	"copysse/internal/infra/hubstate"
	"copysse/internal/infra/sys"
)

// quitIdle es cuánto tiene que llevar el agente sin actividad para que
// `handoff back --stop` lo cierre. Vacía (siempre, salvo en las pruebas de
// punta a punta, que la acortan al compilar con
// -ldflags "-X copysse/internal/compose.quitIdle=1s") = 20 s. No es una
// opción ni una variable de entorno.
var quitIdle string

func handoffQuitIdle() time.Duration {
	d, err := time.ParseDuration(quitIdle)
	if err != nil || d < time.Second {
		return 0
	}
	return d
}

// wireHandoff construye Handoff (este equipo) y HandoffServer (el lado del
// servidor) sobre lo mismo que el almacén (docs/SERVIDOR.md §5).
func (g *Graph) wireHandoff(o Options) (err error) {
	ssh := g.ssh
	link := handoff.Link{SSH: ssh}
	g.Handoff, err = app.NewHandoff(app.HandoffDeps{Hub: g.Hub, Prober: hub.Client{SSH: ssh}, Link: link,
		Snapshots: gitsnap.Snapshots{}, Records: handoff.Records{}, Runtimes: handoff.Runtimes{}, Version: o.Version,
		Self: uploadBinary(o), GOOS: runtime.GOOS, GOARCH: runtime.GOARCH, Rand: rand4})
	if err != nil {
		return err
	}
	if g.ServerSessions, err = app.NewServerSessions(app.ServerSessionsDeps{Handoff: g.Handoff, Remote: link}); err != nil {
		return err
	}
	if g.Devices, err = app.NewDevices(devices()); err != nil {
		return err
	}
	if g.Content, err = app.NewServerContent(app.ServerContentDeps{Hub: g.Hub, Handoff: g.Handoff, Skills: g.Skills,
		Loose: g.Loose, Bundles: g.bundlesAt}); err != nil {
		return err
	}
	if g.ServerRuns, err = g.ServerRunsWith(nil); err != nil {
		return err
	}
	if err = g.wireServerOverview(); err != nil {
		return err
	}
	g.HandoffServer, err = app.NewHandoffServer(app.HandoffServerDeps{Space: handoff.Space{}, Wire: handoff.Wire{},
		Snapshots: gitsnap.Snapshots{}, Tmux: handoff.Tmux{}, Exec: handoff.Exec{}, Runtimes: handoff.Runtimes{},
		Sessions: g.Sessions, Auth: g.Auth, Tools: g.Tools, Accounts: g.Resolver, Logs: hubstate.Logs{}, Version: o.Version,
		Procs: sys.Processes{}, Holder: handoff.Procs{},
		QuitIdle: handoffQuitIdle()})
	return err
}

// uploadBinary es el copysse que sube --install-copysse: esta CLI o, en la
// app de escritorio (CLIBeside), la CLI que va a su lado; sin enlaces.
func uploadBinary(o Options) func() (string, error) {
	return func() (string, error) {
		p, err := os.Executable()
		if err != nil {
			return "", err
		}
		if p, err = filepath.EvalSymlinks(p); err != nil || !o.CLIBeside {
			return p, err
		}
		cli := filepath.Join(filepath.Dir(p), "copysse")
		if !regularFile(cli) {
			return "", errors.New("no encuentro la CLI copysse junto a la app")
		}
		return cli, nil
	}
}

// rand4 son 4 cifras hexadecimales aleatorias (el final del id).
func rand4() string {
	var b [2]byte
	_, _ = rand.Read(b[:])
	return hex.EncodeToString(b[:])
}
