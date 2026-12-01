package domain

import (
	"fmt"
	"path"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// Lo que hay abierto en el servidor (`server sessions`). Todo viene de allí:
// es declarado y se valida y se recorta antes de usarlo.

// HandoffThere es un traspaso que está en el servidor, lo hiciera el equipo
// que lo hiciera.
type HandoffThere struct {
	ID      string    `json:"id"`
	Tool    ToolID    `json:"tool"`
	Chat    string    `json:"chat"`
	Account string    `json:"account"`
	Work    string    `json:"work"`
	Cwd     string    `json:"cwd"`
	Tmux    string    `json:"tmux"`
	From    string    `json:"from,omitempty"`
	Started time.Time `json:"started_at"`
	// Live es el estado del agente. LiveErr: no se pudo saber.
	Live    HandoffLive `json:"live"`
	LiveErr string      `json:"live_error,omitempty"`
	// Unreadable: el estado del traspaso no se pudo leer allí. Tool, Chat,
	// Work y Tmux pueden ir vacíos (LiveErr dice por qué).
	Unreadable bool `json:"unreadable,omitempty"`
}

// RemoteThere es lo que dice `handoff list`: los traspasos y todos los agentes
// abiertos por el usuario ssh, con su hora de inicio (la de `session list` no
// la da de los que tienen una conversación).
type RemoteThere struct {
	Handoffs []HandoffThere `json:"handoffs"`
	Agents   []RemoteProc   `json:"agents"`
	// Truncated: había más y se dejaron fuera los más antiguos.
	Truncated bool `json:"truncated,omitempty"`
}

// Validate comprueba lo que se usará como argumento de otra orden. De uno
// ilegible solo se exige el id: lo demás se limpia con Known.
func (h HandoffThere) Validate() error {
	if h.Unreadable {
		return ValidHandoffID(h.ID)
	}
	for _, err := range []error{ValidHandoffID(h.ID), ValidTmuxName(h.Tmux), ValidWorkName(h.Work), ValidOrigin(h.From)} {
		if err != nil {
			return err
		}
	}
	if !h.Tool.Valid() {
		return fmt.Errorf("herramienta no válida: %q", h.Tool)
	}
	return nil
}

// Known es h sin lo que no valga de uno ilegible.
func (h HandoffThere) Known() HandoffThere {
	if !h.Unreadable {
		return h
	}
	if !h.Tool.Valid() {
		h.Tool = ""
	}
	if ValidWorkName(h.Work) != nil {
		h.Work = ""
	}
	if ValidTmuxName(h.Tmux) != nil {
		h.Tmux = ""
	}
	if ValidOrigin(h.From) != nil {
		h.From = ""
	}
	return h
}

// Owns dice si la conversación chat de tool es la del traspaso.
func (h HandoffThere) Owns(tool ToolID, chat string) bool {
	return h.Chat != "" && h.Chat == chat && (h.Tool == tool || h.Tool == "")
}

// MayRun: su agente está en marcha o no se puede saber.
func (h HandoffThere) MayRun() bool {
	return h.Unreadable || h.LiveErr != "" || h.Live.State == HandoffRunning
}

// MayHold dice si el proceso p puede ser el agente del traspaso: está en
// marcha (o no se sabe) y p trabaja en su carpeta (o no se sabe dónde).
func (h HandoffThere) MayHold(p RemoteProc) bool {
	return h.MayRun() && (h.Tool == p.Tool || h.Tool == "") && (p.Cwd == "" || h.Holds(p.Cwd))
}

// Holds dice si cwd es la carpeta de trabajo del traspaso o está dentro. Si no
// se sabe cuál es, vale cualquiera de las de trabajo.
func (h HandoffThere) Holds(cwd string) bool {
	root := "/" + WorkDir(h.Work)
	i := strings.Index(path.Clean(cwd)+"/", root+"/")
	return cwd != "" && i >= 0
}

// RemoteProc es un proceso del agente en el servidor, con lo que hace falta
// para saber que sigue siendo el mismo.
type RemoteProc struct {
	Tool    ToolID    `json:"tool"`
	PID     int       `json:"pid"`
	Started time.Time `json:"started"`
	Cwd     string    `json:"cwd"`
}

// Ref nombra el proceso tal como se vio: «herramienta:pid@inicio» (unix). Si
// el pid ya es de otro proceso, deja de valer.
func (p RemoteProc) Ref() string {
	return fmt.Sprintf("%s:%d@%d", p.Tool, p.PID, p.Started.Unix())
}

var procRefRe = regexp.MustCompile(`^([a-z][a-z0-9-]{0,31}):([0-9]{1,7})(?:@([0-9]{1,12}))?$`)

// ParseProcRef lee «herramienta:pid[@inicio]»; pinned si lleva el inicio.
func ParseProcRef(s string) (p RemoteProc, pinned, ok bool) {
	m := procRefRe.FindStringSubmatch(s)
	if m == nil {
		return p, false, false
	}
	p.Tool = ToolID(m[1])
	p.PID, _ = strconv.Atoi(m[2])
	if m[3] != "" {
		sec, _ := strconv.ParseInt(m[3], 10, 64)
		p.Started, pinned = time.Unix(sec, 0).UTC(), true
	}
	return p, pinned, ValidPID(p.PID)
}

// maxPID es el mayor pid posible (Linux de 64 bits); el 1 nunca vale.
const maxPID = 1 << 22

// ValidPID: un pid que se puede señalar (nunca 0, 1 ni negativo, que sería un
// grupo de procesos entero).
func ValidPID(n int) bool { return n > 1 && n <= maxPID }

// SameStart dice si dos horas de inicio son del mismo proceso: el sistema la
// calcula desde el arranque y puede bailar un segundo.
func SameStart(a, b time.Time) bool {
	d := a.Sub(b)
	return !a.IsZero() && !b.IsZero() && d >= -2*time.Second && d <= 2*time.Second
}

// RemoteSession es una conversación que está en el servidor.
type RemoteSession struct {
	Tool     ToolID
	Account  string
	ID       string
	Title    string
	Project  string
	Cwd      string
	LastUsed time.Time
	Created  time.Time
	Size     int64
	Messages int
	State    string
	Open     *RemoteProc // nil si no está abierta
}

// Ref nombra la conversación sin confundirla con la de otra cuenta:
// «herramienta:cuenta:id».
func (s RemoteSession) Ref() string { return string(s.Tool) + ":" + s.Account + ":" + s.ID }

// RemoteOpen es lo que dice el copysse del servidor de sus conversaciones.
type RemoteOpen struct {
	Sessions  []RemoteSession
	Processes []RemoteProc
	// Truncated: había más de lo que se admite y se dejó fuera.
	Truncated bool
}

// Confirmaciones y códigos de las sesiones del servidor.
const (
	// ConfirmServerStop: parar algo que copysse no arrancó, o que arrancó
	// otro equipo (peligro).
	ConfirmServerStop = "server_stop"
	// ConfirmServerSessionRm: mandar una conversación del servidor a la
	// papelera de allí (normal: se recupera).
	ConfirmServerSessionRm = "server_session_rm"
)
