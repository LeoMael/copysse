package shell

import (
	"context"
	"sync"

	"copysse/internal/app"
)

// CachedExecPolicy consulta la directiva de ejecución (y si la fija una
// directiva de grupo) una sola vez por arranque: cada consulta es un
// powershell.exe nuevo (~1 s). AllowLocalScripts la vuelve a consultar.
type CachedExecPolicy struct {
	Inner ExecPolicy

	mu     sync.Mutex
	policy *cachedValue
	lock   *cachedLock
}

type cachedValue struct {
	v   string
	err error
}

type cachedLock struct {
	scope, value string
	err          error
}

var (
	_ app.ExecPolicy   = (*CachedExecPolicy)(nil)
	_ app.PolicyLocker = (*CachedExecPolicy)(nil)
)

// ExecutionPolicy es la de Inner, consultada una vez (un error no se guarda).
func (c *CachedExecPolicy) ExecutionPolicy(ctx context.Context) (string, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.policy != nil {
		return c.policy.v, c.policy.err
	}
	v, err := c.Inner.ExecutionPolicy(ctx)
	if err == nil {
		c.policy = &cachedValue{v: v}
	}
	return v, err
}

// PolicyLock es la de Inner, consultada una vez (un error no se guarda).
func (c *CachedExecPolicy) PolicyLock(ctx context.Context) (string, string, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.lock != nil {
		return c.lock.scope, c.lock.value, c.lock.err
	}
	s, v, err := c.Inner.PolicyLock(ctx)
	if err == nil {
		c.lock = &cachedLock{scope: s, value: v}
	}
	return s, v, err
}

// AllowLocalScripts cambia la directiva y olvida lo consultado.
func (c *CachedExecPolicy) AllowLocalScripts(ctx context.Context) error {
	err := c.Inner.AllowLocalScripts(ctx)
	c.mu.Lock()
	c.policy, c.lock = nil, nil
	c.mu.Unlock()
	return err
}
