package opencode

// Client: configuración del envoltorio del ejecutable y errores comunes.

import (
	"errors"
	"time"

	"copysse/internal/infra/sys"
)

// DefaultTimeout es el tiempo máximo de cada llamada a opencode si
// Client.Timeout es cero.
const DefaultTimeout = 2 * time.Minute

// maxOutput limita lo que se captura de stdout cuando no es el contenido
// exportado (listados y mensajes); stderr lo limita sys.Runner.
const maxOutput = 8 << 20

// ErrNotFound indica que el ejecutable opencode no está instalado (o no está
// en el PATH).
var ErrNotFound = errors.New("opencode no está instalado o no está en el PATH")

// ErrNothingExported indica que `opencode auth export` no devolvió ninguna
// credencial (la salida fue "[]").
var ErrNothingExported = errors.New("opencode no tiene credenciales guardadas para exportar")

// Client envuelve el ejecutable opencode. El valor cero sirve: busca
// "opencode" en el PATH, hereda el entorno y usa el servicio de fondo.
type Client struct {
	// Bin es la ruta o el nombre del ejecutable. Vacío = "opencode".
	Bin string
	// Env son variables extra ("CLAVE=valor") que se añaden al entorno
	// heredado, p. ej. XDG_DATA_HOME u OPENCODE_DB. Si no está vacío se
	// fuerza Standalone: el servicio de fondo ya corre con el entorno real y
	// no vería estas variables.
	Env []string
	// Standalone añade --standalone a los subcomandos auth y session:
	// opencode arranca un servidor privado en vez de usar el de fondo.
	Standalone bool
	// Timeout por llamada. Cero = DefaultTimeout.
	Timeout time.Duration
	// Runner ejecuta opencode (el valor cero sirve).
	Runner sys.Runner
}

func (c *Client) bin() string {
	if c.Bin != "" {
		return c.Bin
	}
	return "opencode"
}

func (c *Client) timeout() time.Duration {
	if c.Timeout > 0 {
		return c.Timeout
	}
	return DefaultTimeout
}

func (c *Client) standalone() bool { return c.Standalone || len(c.Env) > 0 }

// subcmd arma argv para un subcomando auth/session, con --standalone si toca
// (`--version` y `debug paths` no lo aceptan).
func (c *Client) subcmd(args ...string) []string {
	if c.standalone() {
		return append([]string{"--standalone"}, args...)
	}
	return args
}
