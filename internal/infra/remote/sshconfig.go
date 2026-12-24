package remote

import (
	"bufio"
	"context"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"

	"copysse/internal/app"
	"copysse/internal/domain"
	"copysse/internal/infra/sys"
)

// Topes al leer ~/.ssh/config y sus Include.
const (
	maxConfigFiles = 16
	maxConfigBytes = 1 << 20
	maxHosts       = 200
	resolveTimeout = 5 * time.Second
	resolveAtOnce  = 4
)

var _ app.SSHConfigHosts = SSH{}

// dest es a dónde lleva un destino según `ssh -G`.
type dest struct {
	domain.SSHHost
	keyAlias string // HostKeyAlias: el nombre que enseña ssh al preguntar
}

// resolve pregunta a ssh (sin conectar) a dónde lleva srv.
func (s SSH) resolve(ctx context.Context, srv domain.Server) (dest, bool) {
	args := append(append([]string{"-G"}, portArgs(srv)...), "--", srv.Target)
	out, err := withAllowedEnv(s.Runner).Run(ctx, sys.Cmd{Bin: s.bin(), Args: args, Timeout: resolveTimeout})
	if err != nil || out.ExitCode != 0 {
		return dest{}, false
	}
	return parseResolved(srv.Target, string(out.Stdout))
}

func parseResolved(alias, out string) (dest, bool) {
	d := dest{SSHHost: domain.SSHHost{Alias: alias, Resolved: true}}
	for _, l := range strings.Split(out, "\n") {
		k, v, _ := strings.Cut(strings.TrimSpace(l), " ")
		if v == "none" {
			continue
		}
		switch strings.ToLower(k) {
		case "user":
			d.User = v
		case "hostname":
			d.HostName = v
		case "hostkeyalias":
			d.keyAlias = v
		case "port":
			d.Port, _ = strconv.Atoi(v)
		case "identityfile":
			d.Identity = append(d.Identity, expandHome(v))
		case "proxyjump":
			d.ProxyJump = v
		}
	}
	return d, d.User != "" && d.HostName != ""
}

// plainDest es usuario@host tal cual, si ssh -G no contestó.
func plainDest(srv domain.Server) dest {
	user, host, ok := strings.Cut(srv.Target, "@")
	if !ok {
		return dest{}
	}
	return dest{SSHHost: domain.SSHHost{Alias: srv.Target, User: user, HostName: strings.Trim(host, "[]"), Port: srv.Port}}
}

// ResolveTarget es a dónde lleva s (app.SSHConfigHosts). ssh -G ejecuta los
// «Match exec» de la configuración: con alguno, no se pregunta.
func (s SSH) ResolveTarget(ctx context.Context, srv domain.Server) (domain.SSHHost, bool) {
	c, err := readSSHConfig()
	if err != nil || c.matchExec || srv.Validate() != nil {
		return domain.SSHHost{}, false
	}
	d, ok := s.resolve(ctx, srv)
	return onlyExisting(d.SSHHost), ok
}

// Hosts son los alias de ~/.ssh/config y sus Include, resueltos con ssh -G
// salvo que haya algún «Match exec».
func (s SSH) Hosts(ctx context.Context) ([]domain.SSHHost, error) {
	c, err := readSSHConfig()
	if err != nil {
		return nil, err
	}
	out := c.hosts
	if c.matchExec {
		return out, nil
	}
	var wg sync.WaitGroup
	slots := make(chan struct{}, resolveAtOnce)
	for i := range out {
		wg.Add(1)
		go func() {
			defer wg.Done()
			slots <- struct{}{}
			defer func() { <-slots }()
			if d, ok := s.resolve(ctx, domain.Server{Target: out[i].Alias}); ok {
				out[i] = onlyExisting(d.SSHHost)
			}
		}()
	}
	wg.Wait()
	return out, ctx.Err()
}

// onlyExisting deja las llaves que existen (ssh -G nombra también las de por
// defecto, estén o no).
func onlyExisting(h domain.SSHHost) domain.SSHHost {
	var keep []string
	for _, p := range h.Identity {
		if fi, err := os.Stat(p); err == nil && fi.Mode().IsRegular() {
			keep = append(keep, p)
		}
	}
	h.Identity = keep
	return h
}

// sshConfig es lo que se lee de ~/.ssh/config.
type sshConfig struct {
	hosts     []domain.SSHHost
	matchExec bool

	home, dir string
	files     int
	left      int64
	seen      map[string]int // alias → índice en hosts
	cur       []int          // los del bloque Host de ahora
}

var matchExecRe = regexp.MustCompile(`(?i)(?:^|[\s!])exec(?:[\s="]|$)`)

func readSSHConfig() (*sshConfig, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return nil, err
	}
	c := &sshConfig{home: home, dir: filepath.Join(home, ".ssh"), left: maxConfigBytes, seen: map[string]int{}}
	c.read(filepath.Join(c.dir, "config"))
	return c, nil
}

// read lee un archivo de configuración. Uno que no se puede leer, o que está
// fuera de la carpeta personal, se salta.
func (c *sshConfig) read(path string) {
	real, err := filepath.EvalSymlinks(path)
	if err != nil || c.files >= maxConfigFiles || c.left <= 0 || !c.inHome(real) {
		return
	}
	f, err := os.Open(real)
	if err != nil {
		return
	}
	defer f.Close()
	if fi, err := f.Stat(); err != nil || !fi.Mode().IsRegular() {
		return
	}
	c.files++
	sc := bufio.NewScanner(io.LimitReader(f, c.left))
	for sc.Scan() {
		c.left -= int64(len(sc.Bytes()) + 1)
		c.line(sc.Text())
	}
}

func (c *sshConfig) inHome(real string) bool {
	home := c.home
	if r, err := filepath.EvalSymlinks(home); err == nil {
		home = r
	}
	rel, err := filepath.Rel(home, real)
	return err == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator))
}

func (c *sshConfig) line(l string) {
	l = strings.TrimSpace(l)
	i := strings.IndexAny(l, " \t=")
	if l == "" || l[0] == '#' || i < 0 {
		return
	}
	key, val := strings.ToLower(l[:i]), strings.TrimSpace(strings.TrimLeft(l[i:], " \t="))
	switch key {
	case "include":
		c.include(val)
	case "match":
		c.cur = nil
		c.matchExec = c.matchExec || matchExecRe.MatchString(val)
	case "host":
		c.block(fields(val))
	default:
		for _, i := range c.cur {
			c.option(&c.hosts[i], key, strings.Trim(val, `"`))
		}
	}
}

// option apunta lo que dice el bloque Host (vale lo primero, como en ssh).
func (c *sshConfig) option(h *domain.SSHHost, key, val string) {
	switch {
	case key == "user" && h.User == "":
		h.User = val
	case key == "hostname" && h.HostName == "":
		h.HostName = val
	case key == "port" && h.Port == 0:
		h.Port = portOf(val)
	case key == "identityfile":
		h.Identity = append(h.Identity, expandHome(val))
	case key == "proxyjump" && h.ProxyJump == "" && val != "none":
		h.ProxyJump = val
	}
}

func portOf(s string) int {
	p, err := strconv.Atoi(s)
	if err != nil || domain.ValidPort(p) != nil {
		return 0
	}
	return p
}

func (c *sshConfig) block(names []string) {
	c.cur = nil
	for _, n := range names {
		if strings.ContainsAny(n, "*?!") || domain.ValidSSHTarget(n) != nil {
			continue
		}
		i, ok := c.seen[n]
		if !ok {
			if len(c.hosts) >= maxHosts {
				return
			}
			i = len(c.hosts)
			c.hosts, c.seen[n] = append(c.hosts, domain.SSHHost{Alias: n}), i
		}
		c.cur = append(c.cur, i)
	}
}

func (c *sshConfig) include(val string) {
	cur := c.cur
	for _, pat := range fields(val) {
		p := expandHome(pat)
		if !filepath.IsAbs(p) {
			p = filepath.Join(c.dir, p)
		}
		files, _ := filepath.Glob(p)
		for _, f := range files {
			c.read(f)
		}
	}
	c.cur = cur
}

// fields separa por espacios, sin las comillas de cada palabra.
func fields(s string) []string {
	var out []string
	for _, f := range strings.Fields(s) {
		if strings.HasPrefix(f, "#") {
			break
		}
		if f = strings.Trim(f, `"`); f != "" {
			out = append(out, f)
		}
	}
	return out
}

func expandHome(p string) string {
	rest, ok := strings.CutPrefix(p, "~/")
	if !ok {
		return p
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return p
	}
	return filepath.Join(home, filepath.FromSlash(rest))
}
