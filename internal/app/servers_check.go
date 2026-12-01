package app

import (
	"context"
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"copysse/internal/domain"
)

// hubTools son las órdenes que necesita el almacén en el servidor.
var hubTools = []string{"sh", "mkdir", "mv", "rm", "cat", "tar", "df", "date", "ls", "chmod", "find", "wc"}

// Espacio libre en el servidor: por debajo de minFreeKB no se sigue.
const (
	minFreeKB  = 100 << 10
	warnFreeKB = 1 << 20
)

// ServerCheckResult es `server check`.
type ServerCheckResult struct {
	Server domain.Server
	Checks []DoctorCheck
	Fixed  bool // se corrigieron los permisos del almacén
	// Installed es dónde quedó copysse si se subió (--install-copysse).
	Installed string
	// Status es lo mismo que Checks, como datos.
	Status *ServerStatus
}

// ServerStatus es lo que se sabe del servidor: el usuario con el que entra
// copysse, el copysse de allí, los agentes y lo que pide pasar el trabajo.
type ServerStatus struct {
	User      string
	Dedicated bool // la cuenta lleva la marca de copysse (false también si no se sabe)
	CanRoot   bool // es root o se puede hacer root (la comprobación sudo)
	Copysse   CopysseThere
	Agents    map[string]string // claude y codex: su versión ("" = no está)
	Tmux, Git string            // su versión ("" = no está)
	FreeKB    int64             // -1 si no se sabe
}

func serverStatus(f *ServerFacts, here string) *ServerStatus {
	return &ServerStatus{User: f.User, Dedicated: f.Dedicated, CanRoot: sudoCheck(f).Danger, Copysse: copysseThere(f, here),
		Agents: map[string]string{"claude": f.Versions["claude"], "codex": f.Versions["codex"]},
		Tmux:   f.Versions["tmux"], Git: f.Versions["git"], FreeKB: f.FreeKB}
}

// Check revisa el servidor con una sola llamada ssh y, si los permisos del
// almacén están abiertos, ofrece corregirlos (fix_perms). Con algún fallo
// devuelve también CheckFailed (código 6).
func (s *Servers) Check(ctx context.Context, name string, c Confirmer) (*ServerCheckResult, error) {
	srv, err := s.Resolve(ctx, name)
	if err != nil {
		return nil, err
	}
	f, err := s.d.Prober.Probe(ctx, srv)
	if err != nil {
		return nil, err
	}
	res := &ServerCheckResult{Server: srv, Checks: s.checks(f, srv), Status: serverStatus(f, s.d.Version)}
	if fix := permFix(res.Checks); fix != nil && c != nil {
		if err := review(ctx, c, &ServerPreview{Server: srv, Checks: res.Checks}); err != nil {
			return nil, err
		}
		ok, err := c.Confirm(ctx, domain.Confirmation{ID: domain.ConfirmFixPerms, Text: fix.Text})
		if err != nil {
			return nil, err
		}
		if ok {
			if err := s.d.Admin.FixPerms(ctx, srv); err != nil {
				return nil, fmt.Errorf("corregir los permisos: %w", err)
			}
			res.Fixed = true
			if f, err = s.d.Prober.Probe(ctx, srv); err != nil {
				return nil, err
			}
			res.Checks, res.Status = s.checks(f, srv), serverStatus(f, s.d.Version)
		}
	}
	for _, ch := range res.Checks {
		if ch.Level == CheckFail {
			return res, &CheckFailed{Checks: res.Checks, First: ch.Msg, Status: res.Status}
		}
	}
	return res, nil
}

func permFix(checks []DoctorCheck) *DoctorFix {
	for _, c := range checks {
		if c.Kind == "perms" && c.Fix != nil {
			return c.Fix
		}
	}
	return nil
}

// serverChecks convierte lo observado en comprobaciones. Lo imprescindible
// para el almacén es un fallo; lo que solo necesita pasar el trabajo (fase
// 3: tmux, git, copysse y los agentes allí) es un aviso.
func serverChecks(f *ServerFacts, srv domain.Server, here string) []DoctorCheck {
	out := []DoctorCheck{{Level: CheckOK, Kind: "ssh", Msg: "ssh conecta con " + srv.Target}}
	out = append(out, osCheck(f), toolsCheck(f), spaceCheck(f), sudoCheck(f))
	if p := permsCheck(f, srv); p != nil {
		out = append(out, *p)
	}
	return append(out, versionCheck(f, "tmux", 2, 0), versionCheck(f, "git", 2, 20), copysseCheck(copysseThere(f, here)),
		versionCheck(f, "claude", 0, 0), versionCheck(f, "codex", 0, 0))
}

func (s *Servers) checks(f *ServerFacts, srv domain.Server) []DoctorCheck {
	return serverChecks(f, srv, s.d.Version)
}

// copysseCheck: un copysse del servidor más antiguo que el de aquí, o que no
// se puede comparar, es un aviso con su arreglo, nunca «bien».
func copysseCheck(c CopysseThere) DoctorCheck {
	if c.State == CopysseMissing {
		return missingCheck("copysse")
	}
	if w := c.UpdateWarning(); w != "" {
		return DoctorCheck{Level: CheckWarn, Kind: "copysse", Msg: w, Detail: "actualízalo desde este equipo",
			CLIHint: ": copysse server check --install-copysse"}
	}
	return DoctorCheck{Level: CheckOK, Kind: "copysse", Msg: "copysse " + c.Version}
}

// missingCheck: name no está, y solo hace falta para pasar el trabajo.
func missingCheck(name string) DoctorCheck {
	return DoctorCheck{Level: CheckWarn, Kind: checkKind(name), Msg: name + " no está en el servidor",
		Detail: "solo hace falta para pasar el trabajo al servidor", CLIHint: " (handoff)"}
}

func checkKind(name string) string {
	if name == "claude" || name == "codex" {
		return "agent." + name
	}
	return name
}

func osCheck(f *ServerFacts) DoctorCheck {
	if f.OS == "Linux" || f.OS == "Darwin" {
		return DoctorCheck{Level: CheckOK, Kind: "os", Msg: fmt.Sprintf("sistema %s %s", f.OS, f.Arch)}
	}
	return DoctorCheck{Level: CheckFail, Kind: "os", Msg: fmt.Sprintf("sistema %q no soportado (se espera Linux o macOS)", f.OS)}
}

func toolsCheck(f *ServerFacts) DoctorCheck {
	var missing []string
	for _, t := range hubTools {
		if !f.Tools[t] {
			missing = append(missing, t)
		}
	}
	if len(missing) == 0 {
		return DoctorCheck{Level: CheckOK, Kind: "tools", Msg: "órdenes básicas del almacén disponibles"}
	}
	return DoctorCheck{Level: CheckFail, Kind: "tools", Msg: "faltan órdenes en el servidor: " + strings.Join(missing, ", "),
		Detail: "instálalas con el gestor de paquetes del servidor (coreutils, tar, findutils)"}
}

func spaceCheck(f *ServerFacts) DoctorCheck {
	free := fmt.Sprintf("%d MiB libres en el servidor", f.FreeKB>>10)
	switch {
	case f.FreeKB < 0:
		return DoctorCheck{Level: CheckWarn, Kind: "space", Msg: "no se pudo saber el espacio libre del servidor"}
	case f.FreeKB < minFreeKB:
		return DoctorCheck{Level: CheckFail, Kind: "space", Msg: free + ": hacen falta al menos 100 MiB"}
	case f.FreeKB < warnFreeKB:
		return DoctorCheck{Level: CheckWarn, Kind: "space", Msg: free + " (pasar el trabajo pedirá al menos 1 GiB)"}
	}
	return DoctorCheck{Level: CheckOK, Kind: "space", Msg: free}
}

// rootGroups son los grupos que dan root o algo equivalente: sudo y, sin
// contraseña, los de contenedores y máquinas virtuales, discos y memoria,
// /etc/shadow y, en Debian, /usr/local (staff). Son los mismos que quita
// setup.sh (lo comprueba una prueba de infra/hub).
var rootGroups = []string{"sudo", "wheel", "admin", "root", "docker", "lxd", "incus", "incus-admin", "libvirt", "libvirtd",
	"microk8s", "disk", "kmem", "shadow", "staff"}

// RootGroups es una copia de rootGroups.
func RootGroups() []string { return slices.Clone(rootGroups) }

// rootGroup: el grupo g da root en un servidor con el sistema osName. En
// macOS, staff es el grupo de todos los usuarios y no da nada.
func rootGroup(g, osName string) bool {
	return slices.Contains(rootGroups, g) && !(g == "staff" && osName == "Darwin")
}

// sudoCheck: el usuario del servidor no debe poder hacerse root, porque un
// agente que corra allí podría usarlo.
func sudoCheck(f *ServerFacts) DoctorCheck {
	why := ""
	switch {
	case f.UID == "0":
		why = "es root"
	case f.Sudo:
		why = "puede hacerse root con sudo o doas"
	default:
		for _, g := range f.Groups {
			if rootGroup(g, f.OS) {
				why = "está en el grupo " + g
			}
		}
	}
	if why == "" {
		return DoctorCheck{Level: CheckOK, Kind: "sudo", Msg: fmt.Sprintf("el usuario %s no tiene sudo", f.User)}
	}
	return DoctorCheck{Level: CheckWarn, Kind: "sudo", Danger: true,
		Msg:    fmt.Sprintf("PELIGRO: el usuario %s %s; un agente que corra en el servidor podría usarlo", f.User, why),
		Detail: "usa un usuario dedicado sin sudo", CLIHint: ": copysse server setup ADMIN@HOST"}
}

// permsCheck avisa si el almacén no es solo del usuario y ofrece chmod.
func permsCheck(f *ServerFacts, srv domain.Server) *DoctorCheck {
	if !f.HubExists {
		return nil
	}
	if f.HubMode == "drwx------" && f.OpenPerms == 0 {
		return &DoctorCheck{Level: CheckOK, Kind: "perms", Msg: srv.Hub() + " solo es accesible por tu usuario (0700/0600)"}
	}
	text := fmt.Sprintf("¿Quitar los permisos del grupo y de otros en %s (chmod -R go-rwx)?", srv.Hub())
	return &DoctorCheck{Level: CheckWarn, Kind: "perms",
		Msg:     fmt.Sprintf("%s tiene permisos abiertos (%s; %d archivos)", srv.Hub(), f.HubMode, f.OpenPerms),
		CLIHint: "chmod -R go-rwx " + srv.Hub(),
		Fix:     &DoctorFix{ID: "fix-perms", Kind: FixChmod, Path: srv.Hub(), Mode: 0o700, Text: text, Label: "Corregir permisos"}}
}

var versionRe = regexp.MustCompile(`(\d+)\.(\d+)`)

// versionCheck: lo que solo hace falta para pasar el trabajo es un aviso.
func versionCheck(f *ServerFacts, name string, major, minor int) DoctorCheck {
	kind, v := checkKind(name), f.Versions[name]
	if v == "" {
		return missingCheck(name)
	}
	if major > 0 && !atLeast(v, major, minor) {
		return DoctorCheck{Level: CheckWarn, Kind: kind, Msg: fmt.Sprintf("%s es antiguo (%s; se necesita %d.%d)", name, v, major, minor)}
	}
	return DoctorCheck{Level: CheckOK, Kind: kind, Msg: v}
}

func atLeast(v string, major, minor int) bool {
	m := versionRe.FindStringSubmatch(v)
	if m == nil {
		return false
	}
	a, _ := strconv.Atoi(m[1])
	b, _ := strconv.Atoi(m[2])
	return a > major || (a == major && b >= minor)
}
