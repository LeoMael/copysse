package domain

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"path"
	"regexp"
	"strings"
	"time"
)

// Pasar el trabajo al servidor (docs/SERVIDOR.md §5). Los nombres que
// viajan como argumentos de una orden remota (id, carpeta de trabajo,
// sesión tmux) solo tienen caracteres seguros y se validan aquí, en los
// dos lados.

// Formas de la foto del proyecto (§5.2).
const (
	SnapshotGit   = "git"   // commit temporal con lo que no tiene commit
	SnapshotRsync = "rsync" // el árbol entero salvo .git, con manifiesto
)

// Cuenta en el servidor durante un traspaso (§5.3). Solo la llave de
// acceso viaja: «Copiar mi sesión» no se ofrece en un traspaso.
const (
	HandoffAuthNone  = "none"  // la cuenta de allí ya tiene sesión, o la iniciarás tú
	HandoffAuthToken = "token" // la llave de acceso de esta cuenta, mientras dure
)

// Estados del agente en el servidor (§5.6).
const (
	HandoffRunning = "running"
	HandoffStopped = "stopped"
	HandoffMissing = "missing"
)

// Confirmaciones del traspaso. with_file y replace son de peligro.
const (
	ConfirmHandoff     = "handoff"
	ConfirmHandoffBack = "handoff_back"
	ConfirmWithFile    = "with_file"
)

// WarnHandoffLogin: la cuenta del servidor no tiene sesión y no viaja
// ninguna llave: hay que iniciarla allí.
const WarnHandoffLogin = "handoff_login"

// HandoffMark empieza lo que escribe el copysse del servidor en stdout: lo
// de antes (un .bashrc ruidoso) se descarta.
const HandoffMark = "@@copysse-handoff-1@@"

// TmuxSocket es el socket propio de copysse (tmux -L): nunca toca las
// sesiones del usuario ni las de SSHorus.
const TmuxSocket = "copysse"

// WorkRoot es la carpeta de las carpetas de trabajo, relativa al $HOME del
// servidor.
const WorkRoot = "copysse-work"

var (
	handoffIDRe = regexp.MustCompile(`^h-[0-9]{8}-[0-9]{4}-[0-9a-f]{4}$`)
	workNameRe  = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{0,26}-[0-9a-f]{6}$`)
	tmuxNameRe  = regexp.MustCompile(`^copysse-[a-z0-9-]{1,40}$`)
)

// NewHandoffID es h-AAAAMMDD-HHMM-xxxx (xxxx: 4 cifras hexadecimales).
func NewHandoffID(now time.Time, rnd string) string {
	return "h-" + now.UTC().Format("20060102-1504") + "-" + rnd
}

// ValidHandoffID comprueba la forma de un id de traspaso.
func ValidHandoffID(id string) error {
	if !handoffIDRe.MatchString(id) {
		return fmt.Errorf("id de traspaso no válido: %q", id)
	}
	return nil
}

// ValidWorkName comprueba el nombre de una carpeta de trabajo.
func ValidWorkName(s string) error {
	if !workNameRe.MatchString(s) {
		return fmt.Errorf("carpeta de trabajo no válida: %q", s)
	}
	return nil
}

// ValidTmuxName comprueba el nombre de una sesión tmux de copysse.
func ValidTmuxName(s string) error {
	if len(s) > 48 || !tmuxNameRe.MatchString(s) {
		return fmt.Errorf("sesión tmux no válida: %q", s)
	}
	return nil
}

// ProjectHash son los 6 primeros caracteres hexadecimales del sha256 del
// remoto git normalizado o, si no hay, de la ruta raíz (§2.1).
func ProjectHash(remote, root string) string {
	key := remote
	if key == "" {
		key = root
	}
	sum := sha256.Sum256([]byte(key))
	return hex.EncodeToString(sum[:])[:6]
}

// slug deja s en minúsculas con solo [a-z0-9-], sin guiones repetidos ni a
// los lados, y como mucho max caracteres ("proyecto" si queda vacío).
func slug(s string, max int) string {
	var b strings.Builder
	dash := false
	for _, r := range strings.ToLower(s) {
		ok := r >= 'a' && r <= 'z' || r >= '0' && r <= '9'
		switch {
		case ok:
			b.WriteRune(r)
			dash = false
		case !dash && b.Len() > 0:
			b.WriteByte('-')
			dash = true
		}
	}
	out := strings.Trim(b.String(), "-")
	if len(out) > max {
		out = strings.Trim(out[:max], "-")
	}
	if out == "" {
		return "proyecto"
	}
	return out
}

// WorkName es <proyecto>-<h6>: el mismo proyecto da siempre el mismo nombre.
func WorkName(project, h6 string) string { return slug(project, 20) + "-" + h6 }

// TmuxName es copysse-<herramienta>-<proyecto>-<h6> (48 caracteres como
// mucho): estable para el mismo proyecto y la misma herramienta.
func TmuxName(tool ToolID, work string) string {
	return "copysse-" + slug(string(tool), 12) + "-" + work
}

// WorkDir es la carpeta de trabajo en el servidor, relativa a su $HOME.
func WorkDir(work string) string { return path.Join(WorkRoot, work) }

// Snapshot es la foto del proyecto que se lleva al servidor.
type Snapshot struct {
	Kind   string `json:"kind"`
	Commit string `json:"commit,omitempty"` // S (git)
	Files  int    `json:"files"`            // archivos que lleva
	Dirty  int    `json:"dirty"`            // distintos del último commit (git)
	Size   int64  `json:"size"`
	// Manifest (rsync): ruta relativa → sha256 de cada archivo, la base
	// para volver archivo por archivo.
	Manifest map[string]string `json:"manifest,omitempty"`
}

// ProjectFacts es lo que se sabe de la carpeta del proyecto antes de la
// foto (§5.4: ignored, runtime.*).
type ProjectFacts struct {
	Git        bool
	Dirty      int      // archivos distintos de HEAD, seguidos o no (sin los ignorados)
	Ignored    []string // ignorados que suelen llevar secretos (.env…): no viajan
	Submodules bool
	LFS        bool
	Runtimes   []string // node, go, python3, cargo, ruby (por sus archivos)
	Size       int64    // lo que ocuparía la foto (aproximado)
}

// HandoffSpec es la cabecera de `handoff accept` (sin secretos): todo lo
// que el servidor necesita saber, validado en los dos lados.
type HandoffSpec struct {
	Format   int    `json:"format"`
	ID       string `json:"id"`
	Tool     ToolID `json:"tool"`
	Chat     string `json:"chat"`
	Account  string `json:"account"` // cuenta en el servidor
	Work     string `json:"work"`
	Subdir   string `json:"subdir,omitempty"` // carpeta del chat dentro del proyecto
	Tmux     string `json:"tmux"`
	Snapshot string `json:"snapshot"`
	Commit   string `json:"commit,omitempty"`
	// Files son las rutas relativas de --with-file, en el orden de las
	// piezas files/<n>.
	Files   []string `json:"files,omitempty"`
	Token   bool     `json:"token,omitempty"` // viaja la llave de acceso
	Replace bool     `json:"replace,omitempty"`
}

// HandoffSpecFormat es la versión de la cabecera.
const HandoffSpecFormat = 1

// Validate comprueba la cabecera antes de usar ningún nombre.
func (s HandoffSpec) Validate() error {
	checks := []error{ValidHandoffID(s.ID), ValidWorkName(s.Work), ValidTmuxName(s.Tmux), ValidAccountName(s.Account)}
	for _, err := range checks {
		if err != nil {
			return err
		}
	}
	switch {
	case s.Format != HandoffSpecFormat:
		return fmt.Errorf("formato de traspaso %d no admitido", s.Format)
	case !s.Tool.Valid():
		return fmt.Errorf("herramienta no válida: %q", s.Tool)
	case s.Snapshot != SnapshotGit && s.Snapshot != SnapshotRsync:
		return fmt.Errorf("foto no válida: %q", s.Snapshot)
	case s.Snapshot == SnapshotGit && !ValidGitSHA(s.Commit):
		return fmt.Errorf("commit no válido: %q", s.Commit)
	}
	if err := ValidRelPath(s.Subdir, true); err != nil {
		return err
	}
	for _, f := range s.Files {
		if err := ValidRelPath(f, false); err != nil {
			return err
		}
	}
	return nil
}

var gitSHARe = regexp.MustCompile(`^[0-9a-f]{40}([0-9a-f]{24})?$`)

// ValidGitSHA: un sha de git completo (sha1 o sha256).
func ValidGitSHA(s string) bool { return gitSHARe.MatchString(s) }

// ValidRelPath comprueba una ruta relativa con «/» que no sale de su raíz:
// sin «..», sin «\», «:» ni NUL, nunca dentro de .git y no vacía (salvo
// con empty). Es la regla de todo lo que se escribe en la carpeta de
// trabajo y al volver.
func ValidRelPath(p string, empty bool) error {
	if p == "" && empty {
		return nil
	}
	bad := p == "" || strings.ContainsAny(p, "\\:\x00\r\n") || strings.HasPrefix(p, "/") || path.Clean(p) != p
	for _, part := range strings.Split(p, "/") {
		bad = bad || part == ".." || part == "." || strings.EqualFold(part, ".git")
	}
	if bad {
		return fmt.Errorf("ruta no válida: %q", p)
	}
	return nil
}
