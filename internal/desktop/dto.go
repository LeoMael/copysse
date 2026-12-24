package desktop

// Tipos serializables del puente (docs/DESKTOP_BRIDGE.md): mismo nombre y
// mismos campos JSON que en desktop/frontend/src/bridge/types.ts. Ninguno
// lleva secretos: los tokens y las frases de paso entran como argumentos
// sueltos de Start* y van directos al caso de uso.

// Line es una línea ya saneada (present.Line) con su tipo.
type Line struct {
	Kind string `json:"kind"` // info | ok | warn | danger | error
	Text string `json:"text"`
}

// Caps son las capacidades de una herramienta.
type Caps struct {
	Sessions    bool `json:"sessions"`
	Export      bool `json:"export"`
	Import      bool `json:"import"`
	Auth        bool `json:"auth"`
	Accounts    bool `json:"accounts"`
	Credentials bool `json:"credentials"`
	// Login: sabe iniciar sesión sola en una cuenta (StartAccountLogin);
	// LiveCheck: sabe comprobar la sesión contra el servidor
	// (StartLiveCheck). Sin ellos, Gestión → Cuentas no ofrece esos botones.
	Login     bool `json:"login"`
	LiveCheck bool `json:"liveCheck"`
	// Hub: sus conversaciones pueden ir al servidor propio (app.Capabilities).
	// Sin ella, Servidor → Conversaciones no ofrece sus cuentas.
	Hub bool `json:"hub"`
	// Handoff: se puede pasar su trabajo al servidor (Hub, no experimental
	// y sabe reanudar). Sin ella, «Pasar el trabajo» no ofrece sus cuentas.
	Handoff bool `json:"handoff"`
}

// Tool es una herramienta registrada.
type Tool struct {
	ID           string `json:"id"`
	Name         string `json:"name"`
	Version      string `json:"version"`
	Detected     bool   `json:"detected"`
	Experimental bool   `json:"experimental"`
	Caps         Caps   `json:"caps"`
	// AuthModes son los modos de llevar el inicio de sesión ("token",
	// "creds") que admite el adaptador; vacío si no admite ninguno.
	AuthModes []string `json:"authModes"`
}

// Account es una fila de la vista de cuentas.
type Account struct {
	Tool    string `json:"tool"`
	Name    string `json:"name"`
	Command string `json:"command"`
	Email   string `json:"email"`
	// EmailSource es de dónde sale el email: "status" (la sesión que usa la
	// cuenta), "stored" (la sesión de claude.ai guardada, cuando la cuenta
	// usa un token) o "remembered" (el último conocido); "" sin email. Con
	// "stored" y "remembered" la UI añade "vía llave de acceso".
	EmailSource string `json:"emailSource"`
	Home        string `json:"home"`
	Auth        string `json:"auth"`     // etiqueta para mostrar (present.OverviewAuth)
	LoggedIn    bool   `json:"loggedIn"` // la herramienta confirma que hay sesión iniciada
	// FormatOnly: la sesión es de una llave y la herramienta solo comprobó
	// su forma, no contra el servidor (StartLiveCheck lo comprueba).
	FormatOnly bool `json:"formatOnly"`
	// SessionClosed: la cuenta usa una sesión copiada (modo creds, «Copiar
	// mi sesión») y la herramienta confirma que se cerró en este equipo
	// (authMode creds && !loggedIn). Gestión → Cuentas ofrece volver a copiarla.
	SessionClosed bool `json:"sessionClosed"`
	Sessions      int  `json:"sessions"` // -1 = no se pudo contar
	Main          bool `json:"main"`
	Active        bool `json:"active"`
}

// Session es una sesión del catálogo.
type Session struct {
	ID      string `json:"id"`
	Title   string `json:"title"`
	Cwd     string `json:"cwd"`
	Size    int64  `json:"size"`
	ModTime string `json:"modTime"` // RFC3339
	Running bool   `json:"running"`
}

// SessionList es el resultado de Sessions.
type SessionList struct {
	Items    []Session `json:"items"`
	Warnings []Line    `json:"warnings"`
}

// ExportReq es la petición de StartExport.
type ExportReq struct {
	Tool            string   `json:"tool"`
	Account         string   `json:"account"`
	IDs             []string `json:"ids"`
	Project         string   `json:"project"`
	WithMemory      bool     `json:"withMemory"`
	WithCheckpoints bool     `json:"withCheckpoints"`
	Out             string   `json:"out"`
	// Share: «Es para otra persona» (app.ExportRequest.Share).
	Share bool `json:"share"`
}

// ImportReq es la petición de StartImport.
type ImportReq struct {
	Path            string `json:"path"`
	Tool            string `json:"tool"`
	Account         string `json:"account"`
	DestCwd         string `json:"destCwd"`
	WithMemory      bool   `json:"withMemory"`
	WithCheckpoints bool   `json:"withCheckpoints"`
	Force           bool   `json:"force"`
	NoRewrite       bool   `json:"noRewrite"`
	DryRun          bool   `json:"dryRun"`
}

// AddAccountReq es la petición de StartAddAccount.
type AddAccountReq struct {
	Tool    string   `json:"tool"`
	Name    string   `json:"name"`
	Command string   `json:"command"`
	Copy    []string `json:"copy"`
}

// ProvisionItems son los elementos que se pueden copiar a una cuenta nueva.
type ProvisionItems struct {
	All      []string `json:"all"`
	Defaults []string `json:"defaults"`
}

// BundleSession es una sesión dentro de un paquete.
type BundleSession struct {
	ID    string `json:"id"`
	Title string `json:"title"`
	Size  int64  `json:"size"`
}

// BundleSummary es lo que trae un paquete (InspectBundle).
type BundleSummary struct {
	Tool           string          `json:"tool"`
	SourceHost     string          `json:"sourceHost"`
	SourceOS       string          `json:"sourceOS"`
	CreatedAt      string          `json:"createdAt"` // RFC3339
	Sessions       []BundleSession `json:"sessions"`
	HasMemory      bool            `json:"hasMemory"`
	HasCheckpoints bool            `json:"hasCheckpoints"`
	Lines          []Line          `json:"lines"`
}

// Check es una comprobación del diagnóstico.
type Check struct {
	ID       string `json:"id"`
	Tool     string `json:"tool"`
	Account  string `json:"account"`
	Level    string `json:"level"` // ok | info | warn | error
	Title    string `json:"title"`
	Detail   string `json:"detail"`
	FixID    string `json:"fixId"`    // "" = no hay arreglo seguro
	FixLabel string `json:"fixLabel"` // texto del botón ("" si no hay arreglo)
}

// TokenSetup es lo que hace falta para crear una llave de acceso (token).
type TokenSetup struct {
	Command  string `json:"command"` // orden para una terminal ("" si la herramienta no la da)
	Intro    []Line `json:"intro"`
	HasToken bool   `json:"hasToken"`
}

// Nombres de los eventos de las operaciones largas.
const (
	EventReview  = "op:review"
	EventConfirm = "op:confirm"
	EventDone    = "op:done"
	EventError   = "op:error"
)

// ReviewEvent es el plan completo, antes de la primera pregunta.
type ReviewEvent struct {
	OpID  string `json:"opId"`
	Lines []Line `json:"lines"`
}

// ConfirmEvent es una pregunta; se contesta con Answer(opId, confirmId, yes).
type ConfirmEvent struct {
	OpID      string `json:"opId"`
	ConfirmID string `json:"confirmId"`
	// Kind es qué se pregunta (el id del motor: handoff, handoff_token,
	// keep_auth, memory…), para que la pantalla pueda explicarlo mejor.
	Kind     string `json:"kind"`
	Question Line   `json:"question"`
	Danger   bool   `json:"danger"`
	// Memory (solo con kind memory, al traer de vuelta un trabajo): lo que
	// la memoria del proyecto añadiría aquí.
	Memory *HandoffMemory `json:"memory,omitempty"`
	// Remove (server_chat_rm y server_ext_rm): lo que se borra del servidor.
	Remove *ChatRemoveInfo `json:"remove,omitempty"`
	// Trash (trash_empty): lo que se borra para siempre de la papelera.
	Trash *TrashEmptyInfo `json:"trash,omitempty"`
	// Code (runs_code y ext_plugin): qué ejecuta cada extensión.
	Code []ExtCode `json:"code,omitempty"`
	// Secrets (with_secrets): qué secretos viajan (nombres o tipos).
	Secrets []string `json:"secrets,omitempty"`
	// Stop (server_stop y handoff_stop): lo que se va a parar.
	Stop *ServerStopInfo `json:"stop,omitempty"`
	// Delivery (no_delivery_passphrase, keep_no_passphrase y unverified_delivery): la entrega.
	Delivery *DeliveryInfo `json:"delivery,omitempty"`
}

// DoneEvent es el final con éxito.
type DoneEvent struct {
	OpID   string   `json:"opId"`
	Lines  []Line   `json:"lines"`
	Resume []string `json:"resume"`
	// ResumeFork va en paralelo a Resume (solo lo llena StartPull): quién
	// subió la conversación (nombre@equipo) si es de otra persona del grupo,
	// y entonces el comando la sigue como rama; "" si es tuya.
	ResumeFork []string `json:"resumeFork"`
	// MemberKeys (solo StartTeamMembers): las llaves del grupo, con el
	// nombre con el que se quita a cada uno. Siempre un array.
	MemberKeys []string `json:"memberKeys"`
	// Handoff (solo StartHandoff): el traspaso hecho y cómo ver el agente.
	Handoff *HandoffStarted `json:"handoff,omitempty"`
	// Back (solo StartHandoffBack): lo que volvió, con los conflictos.
	Back *HandoffReturn `json:"back,omitempty"`
	// SecretCode (solo StartWorkspacePair): el código para abrir un workspace en
	// otro equipo. Es el único secreto que cruza el puente hacia la pantalla:
	// llega una vez, vale una vez y dura 10 minutos. Nunca va en Lines.
	SecretCode string `json:"secretCode,omitempty"`
}

// ErrorEvent es el final con fallo o cancelación (también los fallos a
// medias, con la carpeta de respaldo en Lines).
type ErrorEvent struct {
	OpID     string `json:"opId"`
	Lines    []Line `json:"lines"`
	Canceled bool   `json:"canceled"`
	// Fallback: conviene pasar al método manual (app.ErrFallback, p. ej. la
	// llave automática no apareció a tiempo).
	Fallback bool `json:"fallback"`
	// NeedsPassword: el servidor pide la contraseña (o la frase de la llave).
	NeedsPassword bool `json:"needsPassword"`
}

// FileKind es lo que contiene un archivo (DetectFile): "conversations",
// "account" o "unknown", con la explicación en Detail.
type FileKind struct {
	Kind   string `json:"kind"`
	Detail []Line `json:"detail"`
}

// ChoiceOption es una opción de op:choose (textos ya saneados).
type ChoiceOption struct {
	ID          string `json:"id"`
	Label       string `json:"label"`
	Detail      string `json:"detail"`
	Recommended bool   `json:"recommended"`
}

// EventChoose es una elección entre varias opciones.
const EventChoose = "op:choose"

// ChooseEvent es una elección; se contesta con Choose(opId, chooseId, optionId).
type ChooseEvent struct {
	OpID     string         `json:"opId"`
	ChooseID string         `json:"chooseId"`
	Question Line           `json:"question"`
	Options  []ChoiceOption `json:"options"`
}

// SetupItem es una de las cosas que el equipo necesita (app.SetupItem).
type SetupItem struct {
	ID         string `json:"id"`
	Title      string `json:"title"`
	Detail     string `json:"detail"`
	Needed     bool   `json:"needed"`
	NeedsAdmin bool   `json:"needsAdmin"` // siempre false: lo que lo necesitaría llega con blocked
	Blocked    string `json:"blocked"`    // "" = se puede hacer; si no, por qué no (no se intenta)
}
