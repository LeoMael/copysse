package app

import (
	"context"
	"errors"
	"fmt"
	"slices"

	"copysse/internal/domain"
)

// Cómo se entró en el servidor (ServerAddResult.Auth).
const (
	AuthByKey      = "key"      // con la llave indicada
	AuthByPassword = "password" // con la contraseña que se dio
	AuthBySSH      = "ssh"      // lo que decida ssh: agente, alias, llaves por defecto
)

// maxHostKeys: cuántas huellas nuevas se preguntan en una conexión (el
// servidor y los saltos que haya en medio).
const maxHostKeys = 4

// ConnectOptions es cómo se conecta por primera vez con un servidor.
type ConnectOptions struct {
	// Password: pedir la contraseña (PassSSH) y ofrecérsela a ssh.
	Password bool
	// AskKeyPass: si la llave tiene una frase, pedirla (PassSSHKey) y
	// repetir. Sin ella, el error es ErrNeedsKeyPassphrase.
	AskKeyPass bool
	// HostKey es la huella que la persona ya comprobó (--host-key).
	HostKey string
}

// HostKeyPreview es el servidor cuya huella se va a aceptar.
type HostKeyPreview struct {
	Server domain.Server
	Key    HostKeyUnknown
}

func (*HostKeyPreview) isPreview() {}

// dial ejecuta fn, que conecta con srv, contestando a lo que ssh pregunte. Si
// el servidor es nuevo, la huella se le enseña a una persona (c) y solo se
// sigue si la acepta; sin nadie a quien preguntar, el error la lleva.
func (s *Servers) dial(ctx context.Context, srv domain.Server, o ConnectOptions, c Confirmer, fn func(context.Context) error) error {
	plain := !o.Password && o.HostKey == ""
	if s.d.Passwords == nil || (s.d.TerminalSSH && plain) {
		if !plain {
			return fmt.Errorf("%w: a Servers le falta Passwords", ErrMisconfig)
		}
		return fn(ctx)
	}
	d := &dialer{s: s, srv: srv, o: o, c: c}
	defer d.wipe()
	if err := d.prepare(ctx); err != nil {
		return err
	}
	for {
		err := d.once(ctx, fn)
		if errors.Is(err, ErrAskpassUnsupported) && plain {
			return fn(ctx)
		}
		again, err := d.answer(ctx, err)
		if err != nil || !again {
			return err
		}
	}
}

// dialer es una conexión con sus respuestas.
type dialer struct {
	s    *Servers
	srv  domain.Server
	o    ConnectOptions
	c    Confirmer
	pass []byte
	key  []byte
	ok   []string // huellas aceptadas
}

func (d *dialer) wipe() {
	clear(d.pass)
	clear(d.key)
}

func (d *dialer) prepare(ctx context.Context) error {
	if d.o.HostKey != "" {
		if err := domain.ValidFingerprint(d.o.HostKey); err != nil {
			return usageError("%v", err)
		}
		d.ok = []string{d.o.HostKey}
	}
	if !d.o.Password {
		return nil
	}
	p, err := d.s.d.Passphrases.Passphrase(ctx, PassSSH, false)
	d.pass = []byte(p)
	return err
}

// once conecta una vez. La oferta se queda con sus copias y las borra.
func (d *dialer) once(ctx context.Context, fn func(context.Context) error) error {
	release, err := d.s.d.Passwords.Offer(ctx, d.srv, SSHOffer{Password: slices.Clone(d.pass),
		KeyPassphrase: slices.Clone(d.key), HostKeys: d.ok})
	if err != nil {
		return err
	}
	defer release()
	return fn(ctx)
}

// answer decide qué hacer con el fallo de una conexión: repetirla con lo que
// faltaba o darlo por definitivo.
func (d *dialer) answer(ctx context.Context, err error) (again bool, _ error) {
	var hk *HostKeyUnknown
	switch {
	case errors.As(err, &hk):
		if slices.Contains(d.ok, hk.Fingerprint) || len(d.ok) >= maxHostKeys {
			return false, err
		}
		ok, aerr := askHostKey(ctx, d.c, d.srv, *hk)
		if aerr != nil {
			return false, aerr
		}
		if !ok {
			return false, err
		}
		d.ok = append(d.ok, hk.Fingerprint)
		return true, nil
	case errors.Is(err, ErrNeedsKeyPassphrase) && d.o.AskKeyPass && len(d.key) == 0:
		p, perr := d.s.d.Passphrases.Passphrase(ctx, PassSSHKey, false)
		if perr != nil {
			return false, perr
		}
		d.key = []byte(p)
		return len(d.key) > 0, errIf(len(d.key) == 0, err)
	}
	return false, err
}

func errIf(cond bool, err error) error {
	if cond {
		return err
	}
	return nil
}

// askHostKey enseña la huella y pregunta si se acepta (peligro). Solo vale la
// respuesta de una persona: ni -y ni --accept la dan por buena, porque quien
// los escribe no la ha visto.
func askHostKey(ctx context.Context, c Confirmer, srv domain.Server, hk HostKeyUnknown) (bool, error) {
	if g, ok := c.(*ConfirmGate); ok {
		c = g.ask
	}
	if c == nil {
		return false, nil
	}
	if err := review(ctx, c, &HostKeyPreview{Server: srv, Key: hk}); err != nil {
		return false, err
	}
	return c.Confirm(ctx, domain.Confirmation{ID: domain.ConfirmHostKey, Danger: true, Text: fmt.Sprintf(
		"Es la primera vez que este equipo se conecta con %s. Su huella (%s) es %s. Compárala con la que te da tu proveedor o "+
			"quien lo administra: si no es la misma, puede que no sea tu servidor. ¿Aceptarla?", hk.Host, hk.KeyType, hk.Fingerprint)})
}

// ServerUseRequest es `server use`.
type ServerUseRequest struct {
	Name string
	ConnectOptions
	NoConnect bool  // solo recordarlo, sin red
	Pin       *bool // fijarlo (o quitar la marca a todos) como el de por defecto
}

// ServerUseResult es `server use`.
type ServerUseResult struct {
	Server domain.Server
	Conn   domain.ConnState
	Pinned string // otro servidor que sigue fijado ("" si no hay)
}

// Use marca el servidor como el último usado y, salvo NoConnect, conecta
// con él para dejar la conexión abierta.
func (s *Servers) Use(ctx context.Context, req ServerUseRequest, c Confirmer) (*ServerUseResult, error) {
	srv, err := s.personal(ctx, req.Name)
	if err != nil {
		return nil, err
	}
	if !req.NoConnect {
		err := s.dial(ctx, srv, req.ConnectOptions, c, func(ctx context.Context) error {
			_, err := s.requireBasics(ctx, srv)
			return err
		})
		if err != nil {
			return nil, err
		}
	}
	if req.Pin != nil {
		if srv, err = s.pin(ctx, srv, *req.Pin); err != nil {
			return nil, err
		}
	}
	if err := s.remember(ctx, srv); err != nil {
		return nil, err
	}
	res := &ServerUseResult{Server: srv, Conn: s.state(ctx, srv)}
	list, err := s.d.Repo.ListServers(ctx)
	if err != nil {
		return nil, err
	}
	for _, o := range list {
		if o.Default && o.Name != srv.Name {
			res.Pinned = o.Name
		}
	}
	return res, nil
}

// personal es el servidor nombrado, que no puede ser el de un grupo.
func (s *Servers) personal(ctx context.Context, name string) (domain.Server, error) {
	return resolveFor(ctx, s.d.Repo, name, "")
}

// pin fija srv como el de por defecto o, con on false, quita la marca a todos.
func (s *Servers) pin(ctx context.Context, srv domain.Server, on bool) (domain.Server, error) {
	list, err := s.d.Repo.ListServers(ctx)
	if err != nil {
		return srv, err
	}
	for _, o := range list {
		if on && o.Name == srv.Name || !on && o.Default {
			o.Default = on
			if err := s.d.Repo.SaveServer(ctx, o); err != nil {
				return srv, err
			}
		}
	}
	srv.Default = on
	return srv, nil
}

// remember lo apunta como el último usado (los de un grupo, no: se eligen
// siempre por el grupo).
func (s *Servers) remember(ctx context.Context, srv domain.Server) error {
	m, ok := s.d.Repo.(ServerMemory)
	if !ok || srv.Team != "" {
		return nil
	}
	return m.SetLastUsed(ctx, srv.Name)
}

// Remember apunta el servidor nombrado como el último usado, si lo es de
// verdad. Que no se pueda no estropea lo que se acaba de hacer.
func (s *Servers) Remember(ctx context.Context, name string) {
	if srv, err := s.personal(ctx, name); err == nil && name != "" {
		_ = s.remember(ctx, srv)
	}
}

func (s *Servers) state(ctx context.Context, srv domain.Server) domain.ConnState {
	if s.d.Conns == nil {
		return domain.ConnUnknown
	}
	return s.d.Conns.State(ctx, srv)
}

// ServerDisconnectResult es `server disconnect`.
type ServerDisconnectResult struct {
	Name         string
	WasConnected bool
}

// Disconnect cierra la conexión con el servidor. No borra nada, ni aquí ni allí.
func (s *Servers) Disconnect(ctx context.Context, name string) (*ServerDisconnectResult, error) {
	if s.d.Conns == nil {
		return nil, fmt.Errorf("%w: a Servers le falta Conns", ErrMisconfig)
	}
	srv, err := s.Resolve(ctx, name)
	if err != nil {
		return nil, err
	}
	was, err := s.d.Conns.Disconnect(ctx, srv)
	if err != nil {
		return nil, err
	}
	return &ServerDisconnectResult{Name: srv.Name, WasConnected: was}, nil
}

// LocalKeysResult son las llaves ssh de este equipo y su carpeta.
type LocalKeysResult struct {
	Dir  string
	Keys []domain.LocalKey
}

// LocalKeys lista las llaves privadas de ~/.ssh.
func (s *Servers) LocalKeys(ctx context.Context) (*LocalKeysResult, error) {
	if s.d.KeyList == nil {
		return nil, fmt.Errorf("%w: a Servers le falta KeyList", ErrMisconfig)
	}
	dir, keys, err := s.d.KeyList.ListKeys(ctx)
	if err != nil {
		return nil, err
	}
	return &LocalKeysResult{Dir: dir, Keys: keys}, nil
}

// SSHHostLine es un alias de ~/.ssh/config y el servidor de copysse que ya lo
// usa ("" si ninguno).
type SSHHostLine struct {
	Host       domain.SSHHost
	Registered string
}

// SSHHosts lista los alias de ~/.ssh/config, sin conectar.
func (s *Servers) SSHHosts(ctx context.Context) ([]SSHHostLine, error) {
	if s.d.Hosts == nil {
		return nil, fmt.Errorf("%w: a Servers le falta Hosts", ErrMisconfig)
	}
	hosts, err := s.d.Hosts.Hosts(ctx)
	if err != nil {
		return nil, err
	}
	list, err := s.d.Repo.ListServers(ctx)
	if err != nil {
		return nil, err
	}
	names := map[string]string{}
	for _, srv := range list {
		names[srv.Target] = srv.Name
	}
	out := make([]SSHHostLine, 0, len(hosts))
	for _, h := range hosts {
		out = append(out, SSHHostLine{Host: h, Registered: names[h.Alias]})
	}
	return out, nil
}
