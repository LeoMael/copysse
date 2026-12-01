package claude

import (
	"context"
	"crypto/sha256"
	"sync"
	"time"

	"copysse/internal/app"
)

// Caché de `claude auth status` y `claude --version` (Options.StatusTTL):
// la app de escritorio pregunta el estado de cada cuenta en varias
// pantallas seguidas (Gestión → Cuentas, Diagnóstico) y en Windows cada
// subproceso cuesta. Se guarda por carpeta y por llave (solo su sha256, en
// memoria) y caduca a los StatusTTL; copysse la vacía al instalar o quitar
// un secreto de la cuenta, al cerrar o iniciar sesión, y la app de
// escritorio tras cada operación (app.StatusInvalidator).

var _ app.StatusInvalidator = (*Tool)(nil)

type statusKey struct {
	dir   string
	token [sha256.Size]byte
}

type statusEntry struct {
	st  statusJSON
	ok  bool
	at  time.Time
	err error
}

// statusCache guarda resultados durante ttl.
type statusCache struct {
	ttl     time.Duration
	mu      sync.Mutex
	m       map[statusKey]statusEntry
	version *versionEntry
}

type versionEntry struct {
	v  string
	ok bool
	at time.Time
}

func newStatusCache(ttl time.Duration) *statusCache {
	if ttl <= 0 {
		return nil
	}
	return &statusCache{ttl: ttl, m: map[statusKey]statusEntry{}}
}

func (c *statusCache) get(k statusKey) (statusEntry, bool) {
	if c == nil {
		return statusEntry{}, false
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	e, ok := c.m[k]
	if !ok || time.Since(e.at) > c.ttl {
		return statusEntry{}, false
	}
	return e, true
}

func (c *statusCache) put(k statusKey, e statusEntry) {
	if c == nil {
		return
	}
	e.at = time.Now()
	c.mu.Lock()
	c.m[k] = e
	c.mu.Unlock()
}

// InvalidateStatus vacía la caché (app.StatusInvalidator).
func (t *Tool) InvalidateStatus() {
	if c := t.cache; c != nil {
		c.mu.Lock()
		c.m = map[statusKey]statusEntry{}
		c.version = nil
		c.mu.Unlock()
	}
}

// verifyStatus es runStatus con la caché (si hay StatusTTL). Los errores
// de ejecución no se guardan: se vuelve a intentar.
func (t *Tool) verifyStatus(ctx context.Context, configDir, token string) (statusJSON, bool, error) {
	k := statusKey{dir: configDir, token: sha256.Sum256([]byte(token))}
	if e, ok := t.cache.get(k); ok {
		return e.st, e.ok, e.err
	}
	st, ok, err := t.runStatus(ctx, configDir, token)
	if err == nil {
		t.cache.put(k, statusEntry{st: st, ok: ok})
	}
	return st, ok, err
}

// cachedVersion es Detect con la caché.
func (t *Tool) cachedVersion(ctx context.Context) (string, bool) {
	if c := t.cache; c != nil {
		c.mu.Lock()
		v := c.version
		c.mu.Unlock()
		if v != nil && time.Since(v.at) <= c.ttl {
			return v.v, v.ok
		}
	}
	v, ok := t.detect(ctx)
	if c := t.cache; c != nil && ctx.Err() == nil {
		c.mu.Lock()
		c.version = &versionEntry{v: v, ok: ok, at: time.Now()}
		c.mu.Unlock()
	}
	return v, ok
}
