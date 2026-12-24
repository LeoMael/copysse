package askpass

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net"
	"os"
	"path/filepath"
	"slices"
	"sync"
	"time"

	"copysse/internal/infra/scratch"
)

// ScratchPrefix es el de las carpetas de los sockets (las barre
// compose.SweepScratch si el proceso murió sin borrarlas).
const ScratchPrefix = "ap-"

// maxAnswers: cuántas veces se da la contraseña por oferta (dos ssh a la vez
// pueden intentar ser la conexión maestra).
const maxAnswers = 2

// maxSocket es lo que cabe en la ruta de un socket Unix (104 en macOS).
const maxSocket = 100

// Offer es lo que se puede contestar y para qué destino.
type Offer struct {
	User, Host string   // el destino final, como lo resuelve ssh
	Keys       []string // las llaves del destino (para la frase de una llave)
	Password   []byte
	KeyPass    []byte
	HostKeys   []string // huellas que la persona ya aceptó
}

// Seen es lo que ssh preguntó durante una oferta.
type Seen struct {
	Answered      bool     // se dio la contraseña o la frase de la llave
	NeedsPassword bool     // pidió la contraseña del destino y no la había
	NeedsKeyPass  bool     // pidió la frase de una llave y no la había
	Unknown       *HostKey // huella nueva, sin aceptar
	Refused       bool     // pidió otra cosa (un segundo factor, otro equipo)
}

// Broker contesta a los askpass de una oferta hasta Close.
type Broker struct {
	self  string
	path  string
	token string
	ln    net.Listener
	rm    func() error
	wg    sync.WaitGroup

	mu      sync.Mutex
	offer   Offer
	answers int
	seen    Seen
}

// Listen abre el canal de la oferta o. self es el programa que ejecutará ssh
// ("" = este). La carpeta del socket va en la primera de dirs en la que cabe
// su ruta. Se queda con los secretos de o: Close los borra.
func Listen(self string, o Offer, dirs ...string) (*Broker, error) {
	var err error
	if self == "" {
		if self, err = os.Executable(); err != nil {
			return nil, err
		}
	}
	tok := make([]byte, 32)
	if _, err := rand.Read(tok); err != nil {
		return nil, err
	}
	b := &Broker{self: self, token: hex.EncodeToString(tok), offer: o}
	for _, d := range dirs {
		if err = b.open(d); err == nil {
			b.wg.Add(1)
			go b.serve()
			return b, nil
		}
	}
	if err == nil {
		err = errors.New("no hay dónde abrir el canal de la contraseña")
	}
	return nil, err
}

func (b *Broker) open(parent string) error {
	if parent == "" {
		return errors.New("sin carpeta")
	}
	dir, rm, err := scratch.New(parent, ScratchPrefix)
	if err != nil {
		return err
	}
	p := filepath.Join(dir, "s")
	if len(p) > maxSocket {
		_ = rm()
		return errors.New("la ruta del socket es demasiado larga")
	}
	if err := protect(dir); err != nil {
		_ = rm()
		return err
	}
	ln, err := net.Listen("unix", p)
	if err != nil {
		_ = rm()
		return err
	}
	b.path, b.ln, b.rm = p, ln, rm
	return nil
}

// Env son las variables del ssh que puede preguntar (nunca la contraseña).
func (b *Broker) Env() []string {
	return []string{"SSH_ASKPASS=" + b.self, "SSH_ASKPASS_REQUIRE=force", EnvSocket + "=" + b.path, EnvToken + "=" + b.token}
}

// Close cierra el canal, espera a que termine y borra los secretos y la
// carpeta. Se puede llamar varias veces.
func (b *Broker) Close() {
	_ = b.ln.Close()
	b.wg.Wait()
	b.mu.Lock()
	clear(b.offer.Password)
	clear(b.offer.KeyPass)
	b.offer = Offer{}
	b.mu.Unlock()
	_ = b.rm()
}

// Seen es lo que se preguntó hasta ahora.
func (b *Broker) Seen() Seen {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.seen
}

// Offers dice si se ofrecen la contraseña y la frase de una llave.
func (b *Broker) Offers() (password, keyPass bool) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return len(b.offer.Password) > 0, len(b.offer.KeyPass) > 0
}

func (b *Broker) serve() {
	defer b.wg.Done()
	for {
		c, err := b.ln.Accept()
		if err != nil {
			return
		}
		b.handle(c)
	}
}

// handle contesta a un askpass. Uno por vez: ssh espera su respuesta.
func (b *Broker) handle(c net.Conn) {
	defer c.Close()
	_ = c.SetDeadline(time.Now().Add(ioTimeout))
	if !samePeer(c) {
		return
	}
	var r request
	if readLine(c, &r) != nil || subtle.ConstantTimeCompare([]byte(r.Token), []byte(b.token)) != 1 {
		return
	}
	answer, ok := b.answer(classify(r.Prompt))
	_ = json.NewEncoder(c).Encode(reply{OK: ok, Answer: answer})
}

// answer aplica las reglas de la oferta y apunta lo que se preguntó.
func (b *Broker) answer(q question) (string, bool) {
	b.mu.Lock()
	defer b.mu.Unlock()
	switch q.kind {
	case kindPassword:
		if !sameDest(q.dest, b.offer.User, b.offer.Host) {
			b.seen.Refused = true
			return "", false
		}
		return b.secret(b.offer.Password, &b.seen.NeedsPassword)
	case kindKeyPassphrase:
		if !sameKey(q.path, b.offer.Keys) {
			b.seen.Refused = true
			return "", false
		}
		return b.secret(b.offer.KeyPass, &b.seen.NeedsKeyPass)
	case kindHostKey:
		if slices.Contains(b.offer.HostKeys, q.host.Fingerprint) {
			return q.host.Fingerprint, true
		}
		h := q.host
		b.seen.Unknown = &h
		return "", false
	}
	b.seen.Refused = true
	return "", false
}

func (b *Broker) secret(s []byte, missing *bool) (string, bool) {
	if len(s) == 0 {
		*missing = true
		return "", false
	}
	if b.answers >= maxAnswers {
		return "", false
	}
	b.answers++
	b.seen.Answered = true
	return string(s), true
}
