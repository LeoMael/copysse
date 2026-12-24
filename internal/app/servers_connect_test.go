package app

import (
	"context"
	"errors"
	"slices"
	"testing"

	"copysse/internal/domain"
)

const testPrint = "SHA256:AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA"

// memRepo es un ServerRepo en memoria que recuerda el último usado.
type memRepo struct {
	list []domain.Server
	last string
}

func (r *memRepo) ListServers(context.Context) ([]domain.Server, error) {
	return slices.Clone(r.list), nil
}
func (r *memRepo) SaveServer(_ context.Context, s domain.Server) error {
	r.list = append(slices.DeleteFunc(r.list, func(o domain.Server) bool { return o.Name == s.Name }), s)
	return nil
}
func (r *memRepo) RemoveServer(_ context.Context, n string) error {
	r.list = slices.DeleteFunc(r.list, func(o domain.Server) bool { return o.Name == n })
	return nil
}
func (r *memRepo) LastUsed(context.Context) (string, error) { return r.last, nil }
func (r *memRepo) SetLastUsed(_ context.Context, n string) error {
	r.last = n
	return nil
}

// fakeDial es un ssh con una huella nueva, una contraseña y una llave con frase.
type fakeDial struct {
	offers  []SSHOffer
	cur     *SSHOffer
	open    int
	keyPass string
}

func (f *fakeDial) Offer(_ context.Context, _ domain.Server, o SSHOffer) (func(), error) {
	o.Password, o.KeyPassphrase = slices.Clone(o.Password), slices.Clone(o.KeyPassphrase)
	f.offers, f.cur, f.open = append(f.offers, o), &o, f.open+1
	return func() { f.cur, f.open = nil, f.open-1 }, nil
}

func (f *fakeDial) connect(context.Context) error {
	switch {
	case f.cur == nil:
		return ErrNeedsPassword
	case !slices.Contains(f.cur.HostKeys, testPrint):
		return &HostKeyUnknown{Host: "vps", KeyType: "ED25519", Fingerprint: testPrint}
	case f.keyPass != "" && string(f.cur.KeyPassphrase) != f.keyPass:
		return ErrNeedsKeyPassphrase
	case f.keyPass == "" && string(f.cur.Password) != "buena":
		return ErrWrongPassword
	}
	return nil
}

type phraseMap map[string]string

func (p phraseMap) Passphrase(_ context.Context, kind string, _ bool) (string, error) {
	return p[kind], nil
}

// person contesta a las confirmaciones y apunta las que vio.
type person struct {
	yes  bool
	seen []domain.Confirmation
}

func (p *person) Confirm(_ context.Context, c domain.Confirmation) (bool, error) {
	p.seen = append(p.seen, c)
	return p.yes, nil
}

func TestDialHostKey(t *testing.T) {
	ctx, srv := context.Background(), domain.Server{Name: "vps", Target: "leo@vps"}
	run := func(o ConnectOptions, c Confirmer) (*fakeDial, error) {
		f := &fakeDial{}
		s := &Servers{d: ServersDeps{Passwords: f, Passphrases: phraseMap{PassSSH: "buena"}}}
		err := s.dial(ctx, srv, o, c, f.connect)
		if f.open != 0 {
			t.Error("quedó una oferta abierta")
		}
		return f, err
	}
	pw := ConnectOptions{Password: true}
	p := &person{yes: true}
	if f, err := run(pw, p); err != nil || len(f.offers) != 2 || len(p.seen) != 1 || !p.seen[0].Danger || p.seen[0].ID != domain.ConfirmHostKey {
		t.Fatalf("aceptada: %v %+v", err, p.seen)
	}
	if _, err := run(pw, &person{}); !errors.Is(err, ErrHostKeyUnknown) {
		t.Fatalf("rechazada: %v", err)
	}
	// Ni -y ni --accept valen: nadie ha visto la huella.
	if _, err := run(pw, NewConfirmGate(true, []string{domain.ConfirmHostKey}, nil)); !errors.Is(err, ErrHostKeyUnknown) {
		t.Fatalf("--json: %v", err)
	}
	pw.HostKey = testPrint
	if _, err := run(pw, nil); err != nil {
		t.Fatalf("--host-key: %v", err)
	}
	pw.HostKey = "SHA256:corta"
	if _, err := run(pw, nil); !errors.Is(err, ErrUsage) {
		t.Fatalf("huella mal escrita: %v", err)
	}
}

func TestDialKeyPassphrase(t *testing.T) {
	ctx, srv := context.Background(), domain.Server{Name: "vps", Target: "leo@vps"}
	f := &fakeDial{keyPass: "frase"}
	s := &Servers{d: ServersDeps{Passwords: f, Passphrases: phraseMap{PassSSHKey: "frase"}}}
	o := ConnectOptions{HostKey: testPrint}
	if err := s.dial(ctx, srv, o, nil, f.connect); !errors.Is(err, ErrNeedsPassword) {
		t.Fatalf("sin preguntar: %v", err)
	}
	o.AskKeyPass = true
	if err := s.dial(ctx, srv, o, nil, f.connect); err != nil {
		t.Fatalf("preguntando: %v", err)
	}
	f.keyPass = "otra"
	if err := s.dial(ctx, srv, o, nil, f.connect); !errors.Is(err, ErrNeedsKeyPassphrase) {
		t.Fatalf("la frase mala no se repite sin fin: %v", err)
	}
}

// En la terminal, sin contraseña que ofrecer, pregunta el propio ssh.
func TestDialTerminal(t *testing.T) {
	f := &fakeDial{}
	s := &Servers{d: ServersDeps{Passwords: f, TerminalSSH: true}}
	_ = s.dial(context.Background(), domain.Server{Name: "vps", Target: "leo@vps"}, ConnectOptions{}, nil, f.connect)
	if len(f.offers) != 0 {
		t.Fatal("no debe haber oferta")
	}
}

func TestPickServerOrder(t *testing.T) {
	ctx := context.Background()
	r := &memRepo{list: []domain.Server{{Name: "a", Target: "a"}, {Name: "b", Target: "b"}, {Name: "g", Target: "copysse-x@g", Team: "x"}}}
	pick := func() string {
		s, err := resolveFor(ctx, r, "", "")
		if err != nil {
			return "error"
		}
		return s.Name
	}
	if got := pick(); got != "error" {
		t.Errorf("varios sin elegir: %s", got)
	}
	r.last = "b"
	if got := pick(); got != "b" {
		t.Errorf("el último usado: %s", got)
	}
	s := &Servers{d: ServersDeps{Repo: r}}
	on, off := true, false
	if res, err := s.Use(ctx, ServerUseRequest{Name: "a", NoConnect: true, Pin: &on}, nil); err != nil || !res.Server.Default || r.last != "a" {
		t.Fatalf("fijar: %+v %v", res, err)
	}
	if res, err := s.Use(ctx, ServerUseRequest{Name: "b", NoConnect: true}, nil); err != nil || res.Pinned != "a" || pick() != "a" {
		t.Fatalf("el fijado gana: %+v %v %s", res, err, pick())
	}
	if _, err := s.Use(ctx, ServerUseRequest{Name: "b", NoConnect: true, Pin: &off}, nil); err != nil || pick() != "b" {
		t.Fatalf("sin fijar: %v %s", err, pick())
	}
	if _, err := s.Use(ctx, ServerUseRequest{Name: "g", NoConnect: true}, nil); !errors.Is(err, ErrUsage) {
		t.Errorf("el de un grupo: %v", err)
	}
	s.Remember(ctx, "g")
	if r.last != "b" {
		t.Errorf("el de un grupo no se recuerda: %s", r.last)
	}
}

type countKeys struct {
	SpaceKeys
	n       int
	removed bool
}

func (k *countKeys) KnownSpaces(context.Context, string) ([]string, error) {
	return make([]string, k.n), nil
}
func (k *countKeys) RemoveServer(context.Context, string) (int, error) {
	k.removed = true
	return k.n, nil
}

func TestForget(t *testing.T) {
	ctx := context.Background()
	for _, c := range []struct {
		keys    string
		n       int
		removed bool
		chosen  int
	}{{"", 2, false, 1}, {"", 0, false, 0}, {ForgetKeysRemove, 2, true, 0}, {ForgetKeysKeep, 2, false, 0}} {
		r, k := &memRepo{list: []domain.Server{{Name: "a", Target: "a"}}}, &countKeys{n: c.n}
		g := NewConfirmGate(true, nil, nil)
		res, err := (&Servers{d: ServersDeps{Repo: r, Keys: k}}).Forget(ctx, ServerForgetRequest{Name: "a", Keys: c.keys}, g)
		if err != nil || k.removed != c.removed || len(g.Chosen()) != c.chosen || len(r.list) != 0 || res.LocalKeys != c.n {
			t.Errorf("%+v: %+v %v borradas=%v", c, res, err, k.removed)
		}
	}
	r := &memRepo{list: []domain.Server{{Name: "g", Target: "copysse-x@g", Team: "x"}}}
	if _, err := (&Servers{d: ServersDeps{Repo: r, Keys: &countKeys{}}}).Forget(ctx, ServerForgetRequest{Name: "g"}, nil); !errors.Is(err, ErrUsage) {
		t.Errorf("de un grupo se sale, no se olvida: %v", err)
	}
	if _, err := (&Servers{d: ServersDeps{Repo: r, Keys: &countKeys{}}}).Forget(ctx, ServerForgetRequest{Name: "g", Keys: "x"}, nil); !errors.Is(err, ErrUsage) {
		t.Errorf("--keys x: %v", err)
	}
}
