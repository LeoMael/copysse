package app

import (
	"cmp"
	"context"
	"fmt"
	"strconv"
	"strings"

	"copysse/internal/domain"
)

// minHandoffFreeKB: un traspaso necesita al menos 1 GiB libre (§5.4).
const minHandoffFreeKB = 1 << 20

// CheckBusy es la comprobación de un traspaso de ese proyecto que ya está
// en el servidor (CheckFailed.Busy).
const CheckBusy = "busy"

// handoffEnv es lo que se sabe del servidor antes de pasar el trabajo.
type handoffEnv struct {
	facts  *ServerFacts
	remote *HandoffFacts // nil si copysse no está allí
	bin    string
	checks []DoctorCheck
	busy   bool
	// there es el copysse que se usará allí y audited, que lleva las
	// correcciones sin las que no se pasa el trabajo (auditedCopysse).
	there   CopysseThere
	audited bool
	// installed: se subió el de este equipo al revisar.
	installed bool
	// willInstall: con --dry-run, copysse se subiría (o se actualizaría) al
	// pasar el trabajo.
	willInstall bool
}

// probe revisa el servidor (§5.4): la sonda del almacén y, si copysse está
// allí (o se instala con --install-copysse), su `handoff inspect`.
func (h *Handoff) probe(ctx context.Context, pl *handoffPlan, req HandoffRequest, c Confirmer) (*handoffEnv, error) {
	f, err := h.d.Prober.Probe(ctx, pl.srv)
	if err != nil {
		return nil, err
	}
	env := &handoffEnv{facts: f, bin: remoteBin(pl.srv, f)}
	if err := h.ensureCopysse(ctx, pl, req, c, env); err != nil {
		return nil, err
	}
	if err := h.inspect(ctx, pl, env); err != nil {
		return nil, err
	}
	if err := h.replaceLiar(ctx, pl, req, c, env); err != nil {
		return nil, err
	}
	env.busy = env.remote != nil && (env.remote.Tmux || env.remote.WorkDir)
	env.checks = h.checks(ctx, pl, env, req)
	return env, nil
}

// inspect pregunta al copysse de allí, si está, y mira si lleva las
// correcciones sin las que no se pasa el trabajo.
func (h *Handoff) inspect(ctx context.Context, pl *handoffPlan, env *handoffEnv) (err error) {
	if pl.srv.Bin == "" && env.facts.CopyssePath == "" {
		return nil
	}
	env.remote, err = h.d.Link.Inspect(ctx, pl.srv, HandoffInspect{Bin: env.bin, Tool: pl.lc.tool.ID(),
		Account: pl.account, Work: pl.work, Tmux: pl.tmux, Runtimes: pl.facts.Runtimes})
	if err != nil {
		return err
	}
	env.there = CopysseThere{Path: env.bin, Version: cleanVersion(env.remote.Version), Here: cleanVersion(h.d.Version)}
	env.there.State = stateCopysse(env.there.Version, env.there.Here)
	env.audited, err = h.auditedCopysse(ctx, pl.srv, env)
	return err
}

// replaceLiar cambia, con --install-copysse y su propia confirmación, un
// copysse que se declara igual o más nuevo, pero no lleva las correcciones.
func (h *Handoff) replaceLiar(ctx context.Context, pl *handoffPlan, req HandoffRequest, c Confirmer, env *handoffEnv) error {
	if env.remote == nil || env.audited || env.installed || env.willInstall || !req.InstallCopysse || pl.srv.Bin != "" {
		return nil
	}
	if req.DryRun {
		env.willInstall = true
		return nil
	}
	bin, err := h.upload().Reinstall(ctx, pl.srv, env.facts, c)
	if err != nil {
		return err
	}
	h.uploaded(env, bin)
	return h.inspect(ctx, pl, env)
}

// uploaded anota el copysse que se acaba de subir.
func (h *Handoff) uploaded(env *handoffEnv, bin string) {
	env.installed, env.bin, env.facts.CopyssePath = true, bin, bin
	env.facts.Versions["copysse"] = h.d.Version
}

// ensureCopysse sube este copysse si falta, es más antiguo o no se sabe, y se
// pidió --install-copysse (con --dry-run solo se anota que se subirá).
func (h *Handoff) ensureCopysse(ctx context.Context, pl *handoffPlan, req HandoffRequest, c Confirmer, env *handoffEnv) error {
	f := env.facts
	if pl.srv.Bin != "" || !req.InstallCopysse || !needsUpload(copysseThere(f, h.d.Version)) {
		return nil
	}
	if req.DryRun {
		env.willInstall = true
		return nil
	}
	bin, err := h.upload().Run(ctx, pl.srv, f, c)
	if err != nil {
		return err
	}
	h.uploaded(env, bin)
	return nil
}

// upload sube este copysse al servidor (§12.5).
func (h *Handoff) upload() CopysseUpload {
	return CopysseUpload{Link: h.d.Link, Self: h.d.Self, GOOS: h.d.GOOS, GOARCH: h.d.GOARCH, Version: h.d.Version}
}

// samePlatform compara runtime.GOOS/GOARCH con `uname -sm`.
func samePlatform(goos, goarch, unameS, unameM string) bool {
	arch := map[string][]string{"amd64": {"x86_64", "amd64"}, "arm64": {"aarch64", "arm64"}}
	return strings.EqualFold(goos, unameS) && containsStr(arch[goarch], unameM)
}

func containsStr(list []string, s string) bool {
	for _, v := range list {
		if v == s {
			return true
		}
	}
	return false
}

// checks son las comprobaciones de §5.4. Lo imprescindible es un fallo.
func (h *Handoff) checks(ctx context.Context, pl *handoffPlan, env *handoffEnv, req HandoffRequest) []DoctorCheck {
	f := env.facts
	out := []DoctorCheck{{Level: CheckOK, Kind: "ssh", Msg: "ssh conecta con " + pl.srv.Target}, osCheck(f),
		h.copysseCheck(env), minVersion(f, "tmux", 2, 0)}
	if pl.kind == domain.SnapshotGit {
		out = append(out, minVersion(f, "git", 2, 20), h.localGitCheck(ctx))
	}
	out = append(out, h.agentCheck(ctx, pl, f), accountCheck(pl, env.remote), h.spaceCheck(pl, f), sudoCheck(f))
	out = append(out, h.runtimeChecks(ctx, pl, env.remote)...)
	out = append(out, ignoredChecks(pl)...)
	if p := permsCheck(f, pl.srv); p != nil {
		out = append(out, *p)
	}
	if env.busy {
		out = append(out, busyCheck(pl, req.Replace))
	}
	return out
}

// copysseCheck: sin las correcciones de la auditoría es un fallo; más antiguo
// que el de aquí, o sin saberse, un aviso.
func (h *Handoff) copysseCheck(env *handoffEnv) DoctorCheck {
	switch {
	case env.willInstall && env.remote == nil:
		return DoctorCheck{Level: CheckWarn, Kind: "copysse", Msg: "copysse no está en el servidor: se subirá al pasar el " +
			"trabajo (--install-copysse)"}
	case env.willInstall:
		return DoctorCheck{Level: CheckWarn, Kind: "copysse", Msg: cmp.Or(env.there.UpdateWarning(), "al copysse del servidor ("+
			cmp.Or(env.there.Version, "no dice su versión")+") le faltan correcciones de seguridad") + ": se actualizará al pasar el " +
			"trabajo (--install-copysse)"}
	case env.remote == nil:
		return DoctorCheck{Level: CheckFail, Kind: "copysse", Msg: "copysse no está en el servidor",
			CLIHint: "instálalo con --install-copysse (sube este mismo binario si el sistema coincide)"}
	case !env.audited:
		return DoctorCheck{Level: CheckFail, Kind: "copysse", Msg: fmt.Sprintf("al copysse del servidor (%s) le faltan correcciones "+
			"de seguridad, o no se puede saber si las lleva: para pasar el trabajo hace falta %s o posterior",
			cmp.Or(env.there.Version, "no dice su versión"), domain.MinHandoffVersion), CLIHint: "actualízalo con --install-copysse"}
	}
	if w := env.there.UpdateWarning(); w != "" {
		return DoctorCheck{Level: CheckWarn, Kind: "copysse", Msg: w, CLIHint: "actualízalo con --install-copysse"}
	}
	return DoctorCheck{Level: CheckOK, Kind: "copysse", Msg: "copysse en el servidor: " + env.there.Version}
}

// sameOrNewer: la versión remota es al menos de la misma versión menor que
// la local. Si alguna no tiene número (una compilación de desarrollo), vale.
func sameOrNewer(remote, local string) bool {
	m := versionRe.FindStringSubmatch(local)
	if m == nil || versionRe.FindStringSubmatch(remote) == nil {
		return true
	}
	a, _ := strconv.Atoi(m[1])
	b, _ := strconv.Atoi(m[2])
	return atLeast(remote, a, b)
}

func minVersion(f *ServerFacts, name string, major, minor int) DoctorCheck {
	v := f.Versions[name]
	if v == "" || !atLeast(v, major, minor) {
		return DoctorCheck{Level: CheckFail, Kind: name, Msg: fmt.Sprintf("hace falta %s %d.%d o posterior en el servidor (hay: %q)",
			name, major, minor, v), Detail: "instálalo con el gestor de paquetes del servidor"}
	}
	return DoctorCheck{Level: CheckOK, Kind: name, Msg: v}
}

// localGitCheck: volver usa `git merge-tree --merge-base` (git 2.40).
func (h *Handoff) localGitCheck(ctx context.Context) DoctorCheck {
	v := h.d.Snapshots.GitVersion(ctx)
	if !atLeast(v, 2, 40) {
		return DoctorCheck{Level: CheckFail, Kind: "git.local", Msg: fmt.Sprintf("hace falta git 2.40 o posterior en este equipo "+
			"para traer el trabajo de vuelta (hay: %q)", v)}
	}
	return DoctorCheck{Level: CheckOK, Kind: "git.local", Msg: "git aquí: " + v}
}

func (h *Handoff) agentCheck(ctx context.Context, pl *handoffPlan, f *ServerFacts) DoctorCheck {
	name := string(pl.lc.tool.ID())
	v := f.Versions[name]
	if v == "" {
		return DoctorCheck{Level: CheckFail, Kind: "agent", Msg: name + " no está en el servidor (con la shell de login)",
			Detail: "instálalo allí con el usuario con el que entra copysse"}
	}
	if here, ok := pl.lc.tool.Detect(ctx); ok && !sameOrNewer(v, here) {
		return DoctorCheck{Level: CheckWarn, Kind: "agent", Msg: fmt.Sprintf("%s del servidor es más antiguo (%s; aquí %s)", name, v, here)}
	}
	return DoctorCheck{Level: CheckOK, Kind: "agent", Msg: name + " en el servidor: " + v}
}

func accountCheck(pl *handoffPlan, r *HandoffFacts) DoctorCheck {
	switch {
	case r == nil:
		return DoctorCheck{Level: CheckWarn, Kind: "account", Msg: "no se pudo mirar la cuenta del servidor"}
	case !r.Account:
		return DoctorCheck{Level: CheckFail, Kind: "account", Msg: fmt.Sprintf("la cuenta %s no existe en el servidor", pl.account),
			CLIHint: "créala allí con «copysse account add» o elige otra con --remote-account"}
	case !r.LoggedIn:
		return DoctorCheck{Level: CheckWarn, Kind: "account", Msg: fmt.Sprintf("la cuenta %s del servidor no tiene sesión", pl.account)}
	}
	return DoctorCheck{Level: CheckOK, Kind: "account", Msg: fmt.Sprintf("la cuenta %s del servidor tiene sesión", pl.account)}
}

func (h *Handoff) spaceCheck(pl *handoffPlan, f *ServerFacts) DoctorCheck {
	need := max((2*pl.facts.Size+pl.lc.session.Size)>>10, minHandoffFreeKB)
	if f.FreeKB >= 0 && f.FreeKB < need {
		return DoctorCheck{Level: CheckFail, Kind: "space", Msg: fmt.Sprintf("%d MiB libres en el servidor: hacen falta %d MiB",
			f.FreeKB>>10, need>>10)}
	}
	return DoctorCheck{Level: CheckOK, Kind: "space", Msg: fmt.Sprintf("%d MiB libres en el servidor", f.FreeKB>>10)}
}

func (h *Handoff) runtimeChecks(ctx context.Context, pl *handoffPlan, r *HandoffFacts) []DoctorCheck {
	if r == nil || len(pl.facts.Runtimes) == 0 {
		return nil
	}
	here := h.d.Runtimes.Versions(ctx, pl.facts.Runtimes)
	var out []DoctorCheck
	for _, n := range pl.facts.Runtimes {
		there, mine := r.Runtimes[n], here[n]
		c := DoctorCheck{Level: CheckOK, Kind: "runtime." + n, Msg: fmt.Sprintf("%s: %s", n, there)}
		switch {
		case there == "":
			c = DoctorCheck{Level: CheckWarn, Kind: c.Kind, Msg: n + " no está en el servidor (el proyecto lo usa)"}
		case major(there) != major(mine) && mine != "":
			c = DoctorCheck{Level: CheckWarn, Kind: c.Kind, Msg: fmt.Sprintf("%s %s allí, %s aquí", n, major(there), major(mine))}
		}
		out = append(out, c)
	}
	return out
}

func major(v string) string {
	if m := versionRe.FindStringSubmatch(v); m != nil {
		return m[1]
	}
	return ""
}

// ignoredChecks avisan de lo que no viaja: los archivos sensibles que no
// van con --with-file y los submódulos; y de cómo viaja LFS.
func ignoredChecks(pl *handoffPlan) []DoctorCheck {
	var out []DoctorCheck
	if left := pl.ignored(); len(left) > 0 {
		out = append(out, DoctorCheck{Level: CheckWarn, Kind: "ignored", Msg: "no se llevan: " + strings.Join(left, ", "),
			CLIHint: "si el agente los necesita, añádelos con --with-file RUTA (--accept with_file)"})
	}
	if pl.facts.Submodules {
		out = append(out, DoctorCheck{Level: CheckWarn, Kind: "ignored", Msg: "los submódulos no se llevan"})
	}
	if pl.facts.LFS {
		out = append(out, lfsCheck(pl.kind))
	}
	return out
}

// lfsCheck: con git, un archivo de LFS sin cambios viaja como el puntero de
// HEAD (allí el agente ve el puntero, no el contenido) y uno nuevo o
// cambiado sin subir hace fallar la foto; con rsync viajan enteros.
func lfsCheck(kind string) DoctorCheck {
	if kind == domain.SnapshotRsync {
		return DoctorCheck{Level: CheckWarn, Kind: "lfs", Msg: "los archivos de git LFS viajan enteros (con el árbol " +
			"entero no hay punteros)"}
	}
	return DoctorCheck{Level: CheckWarn, Kind: "lfs", Msg: "los archivos de git LFS viajan como su puntero: allí el " +
		"agente no ve su contenido", Detail: "uno nuevo o cambiado sin subir a LFS no se puede llevar: haz commit de él " +
		"con git lfs antes"}
}

// ignored es lo que no viaja (HandoffPreview.Ignored): los ignorados y los
// sin seguimiento que suelen llevar secretos, salvo los --with-file (nunca
// nil).
func (pl *handoffPlan) ignored() []string {
	out := []string{}
	for _, p := range pl.facts.Ignored {
		if !hasWithFile(pl.files, p) {
			out = append(out, p)
		}
	}
	return out
}

func hasWithFile(fs []withFile, rel string) bool {
	for _, f := range fs {
		if f.rel == rel {
			return true
		}
	}
	return false
}

func busyCheck(pl *handoffPlan, replace bool) DoctorCheck {
	msg := fmt.Sprintf("ya hay un traspaso de este proyecto en el servidor (sesión %s o carpeta ~/%s)", pl.tmux,
		domain.WorkDir(pl.work))
	if replace {
		return DoctorCheck{Level: CheckWarn, Kind: CheckBusy, Danger: true, Msg: msg + ": se reemplazará (--replace)"}
	}
	return DoctorCheck{Level: CheckFail, Kind: CheckBusy, Msg: msg, CLIHint: "tráelo de vuelta o usa --replace (--accept replace)"}
}
