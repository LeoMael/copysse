package claude

// Llavero de macOS (Keychain) mediante la herramienta /usr/bin/security.
//
// Todo es independiente del sistema operativo para poder probarlo en Linux
// con un `security` falso; solo keychain_darwin.go activa su uso de verdad.
//
// EXPERIMENTAL: la documentación de Claude Code dice que en macOS guarda las
// credenciales en el Llavero y que, con CLAUDE_CONFIG_DIR, la entrada depende
// de esa carpeta, pero NO documenta el servicio ni la cuenta. Lo que se asume
// aquí (resolve) hay que verificarlo en un Mac real.

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"copysse/internal/infra/sys"
)

// KeychainServiceEnv permite fijar el servicio del Llavero (o varios
// candidatos separados por comas; se usa el primero que exista y, si no
// existe ninguno, el primero) cuando la deducción automática no acierta.
const KeychainServiceEnv = "COPYSSE_CLAUDE_KEYCHAIN_SERVICE"

// keychainBaseService es el servicio que se asume para la carpeta principal
// (~/.claude sin CLAUDE_CONFIG_DIR). EXPERIMENTAL: no documentado.
const keychainBaseService = "Claude Code-credentials"

// keychainListPrefix filtra las entradas de Claude Code en `dump-keychain`.
const keychainListPrefix = "Claude Code"

// errSecItemNotFound es el código de salida de `security` cuando no existe
// la entrada.
const errSecItemNotFound = 44

// keychain configura el acceso al Llavero.
type keychain struct {
	runner  sys.Runner    // ejecuta security
	enabled bool          // usar el Llavero (macOS)
	bin     string        // ruta absoluta de security: no se ejecuta otra del PATH
	timeout time.Duration // límite de cada llamada
	// lineMax es el largo máximo de una orden por stdin en `security -i`.
	// EXPERIMENTAL: `security` lee las órdenes con un búfer de unos 4 KiB;
	// si las credenciales no caben se escribe el archivo en vez de pasar el
	// secreto por argv. Cada escritura se comprueba releyéndola.
	lineMax int
}

func defaultKeychain() keychain {
	return keychain{enabled: nativeKeychain, bin: "/usr/bin/security", timeout: 30 * time.Second, lineMax: 4000}
}

// AmbiguousServiceError indica que no se puede saber qué entrada del
// Llavero corresponde a una carpeta: hay entradas de Claude Code para otras
// carpetas y ninguna coincide con la deducida. Found son nombres de
// servicio (no secretos).
type AmbiguousServiceError struct {
	ConfigDir string
	Guess     string
	Found     []string
}

func (e *AmbiguousServiceError) Error() string {
	return fmt.Sprintf("EXPERIMENTAL: no sé qué entrada del Llavero usa Claude Code para %s. Encontré %s y ninguna "+
		"coincide con la deducida (%q). Mira en Acceso a Llaveros cuál es la de esa cuenta (o inicia sesión en ella "+
		"con `claude` y busca la entrada nueva) y repite con %s=\"<servicio>\"",
		e.ConfigDir, quoteList(e.Found), e.Guess, KeychainServiceEnv)
}

func quoteList(ss []string) string {
	q := make([]string, len(ss))
	for i, s := range ss {
		q[i] = strconv.Quote(s)
	}
	return strings.Join(q, ", ")
}

// keychainTarget es la entrada del Llavero elegida para una carpeta.
type keychainTarget struct {
	Service   string
	Account   string // de la entrada existente; vacía si no hay
	Exists    bool   // ya hay una entrada con ese servicio
	Confirmed bool   // se puede escribir ahí sin adivinar
	Source    string // explicación para diagnósticos
}

// resolve elige el servicio del Llavero para configDir. EXPERIMENTAL. Orden:
//  1. COPYSSE_CLAUDE_KEYCHAIN_SERVICE (uno o varios candidatos): manda siempre.
//  2. Carpeta principal (~/.claude sin CLAUDE_CONFIG_DIR): "Claude Code-credentials".
//  3. Otra carpeta: "Claude Code-credentials-<8 hex del SHA-256 de la ruta>"
//     (sin confirmar). Si no existe, se listan las de Claude Code con
//     `dump-keychain` (solo metadatos): si hay de otras carpetas es ambiguo
//     y se da error pidiendo la variable; si no, se devuelve la deducida sin
//     confirmar (Confirmed=false: no se escribe en ella).
func (k keychain) resolve(ctx context.Context, configDir string) (keychainTarget, error) {
	if v := strings.TrimSpace(os.Getenv(KeychainServiceEnv)); v != "" {
		return k.resolveFromEnv(ctx, v)
	}
	if isDefaultConfigDir(configDir) {
		acct, ok, err := k.lookup(ctx, keychainBaseService)
		if err != nil {
			return keychainTarget{}, err
		}
		return keychainTarget{Service: keychainBaseService, Account: acct, Exists: ok, Confirmed: true,
			Source: "nombre habitual de la carpeta principal"}, nil
	}
	return k.resolveHashed(ctx, configDir)
}

func (k keychain) resolveFromEnv(ctx context.Context, v string) (keychainTarget, error) {
	var cands []string
	for _, s := range strings.Split(v, ",") {
		if s = strings.TrimSpace(s); s != "" {
			cands = append(cands, s)
		}
	}
	if len(cands) == 0 {
		return keychainTarget{}, fmt.Errorf("%s está vacía", KeychainServiceEnv)
	}
	src := "elegido por " + KeychainServiceEnv
	for _, s := range cands {
		acct, ok, err := k.lookup(ctx, s)
		if err != nil {
			return keychainTarget{}, err
		}
		if ok {
			return keychainTarget{Service: s, Account: acct, Exists: true, Confirmed: true, Source: src}, nil
		}
	}
	return keychainTarget{Service: cands[0], Confirmed: true, Source: src}, nil
}

func (k keychain) resolveHashed(ctx context.Context, configDir string) (keychainTarget, error) {
	guesses := hashedServiceGuesses(configDir)
	for _, s := range guesses {
		acct, ok, err := k.lookup(ctx, s)
		if err != nil {
			return keychainTarget{}, err
		}
		if ok {
			return keychainTarget{Service: s, Account: acct, Exists: true, Confirmed: true,
				Source: "deducido del SHA-256 de la carpeta y encontrado en el Llavero"}, nil
		}
	}
	all, err := k.listServices(ctx)
	if err != nil {
		return keychainTarget{}, err
	}
	var others []string
	for _, s := range all {
		if strings.HasPrefix(s, keychainBaseService+"-") {
			others = append(others, s)
		}
	}
	if len(others) > 0 {
		return keychainTarget{}, &AmbiguousServiceError{ConfigDir: configDir, Guess: guesses[0], Found: others}
	}
	return keychainTarget{Service: guesses[0], Source: "deducido del SHA-256 de la carpeta, sin confirmar"}, nil
}

// hashedServiceGuesses son los servicios candidatos para una carpeta que no
// es la principal. EXPERIMENTAL: el sufijo no está documentado.
func hashedServiceGuesses(configDir string) []string {
	var out []string
	seen := map[string]bool{}
	for _, d := range []string{configDir, filepath.Clean(configDir)} {
		sum := sha256.Sum256([]byte(d))
		s := keychainBaseService + "-" + hex.EncodeToString(sum[:])[:8]
		if !seen[s] {
			seen[s] = true
			out = append(out, s)
		}
	}
	return out
}

// isDefaultConfigDir indica si configDir es la carpeta principal tal como
// la usa Claude Code sin CLAUDE_CONFIG_DIR: con la variable definida, Claude
// Code usa una entrada propia de esa carpeta aunque sea ~/.claude.
func isDefaultConfigDir(configDir string) bool {
	if os.Getenv(EnvConfigDir) != "" {
		return false
	}
	if configDir == "" {
		return true
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return false
	}
	return sameDir(configDir, filepath.Join(home, ".claude"))
}

func sameDir(a, b string) bool {
	a, b = filepath.Clean(a), filepath.Clean(b)
	if a == b {
		return true
	}
	ra, err1 := filepath.EvalSymlinks(a)
	rb, err2 := filepath.EvalSymlinks(b)
	return err1 == nil && err2 == nil && ra == rb
}
