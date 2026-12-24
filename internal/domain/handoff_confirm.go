package domain

// Confirmaciones de peligro del traspaso (además de with_file y replace):
// nunca las acepta -y, solo --accept.
const (
	// ConfirmHandoffToken: va la llave de acceso, que dura un año, al
	// servidor mientras dure el traspaso.
	ConfirmHandoffToken = "handoff_token"
	// ConfirmKeepAuth: al volver, la llave se queda instalada en la cuenta
	// del servidor.
	ConfirmKeepAuth = "keep_auth"
)

// ConfirmServerRun: usar en el servidor una conversación guardada (normal).
const ConfirmServerRun = "server_run"

// WarnOriginNotSaved: el trabajo volvió, pero la versión nueva no se pudo
// guardar en el workspace del que salió.
const WarnOriginNotSaved = "origin_not_saved"

// HandoffSharedUser: el usuario del servidor no es dedicado (o no se sabe),
// así que el agente podrá leer todo lo suyo. Es la clave del aviso de la
// vista previa y de su confirmación, normal (-y la acepta).
const HandoffSharedUser = "handoff_shared_user"

// WarnHandoffOthers: en la carpeta de trabajo del servidor había otras
// conversaciones (p. ej. tras /clear) y se borraron con ella: no vuelven.
const WarnHandoffOthers = "handoff_others"

// WarnHandoffSkipped: la limpieza del servidor no tocó algo de la cuenta
// porque no es un archivo normal o está tras un enlace (p. ej. un
// history.jsonl de dotfiles): pueden quedar allí restos del traspaso.
const WarnHandoffSkipped = "handoff_skipped"

// Qué pasó con la memoria del proyecto al volver (HandoffBack).
const (
	MemoryUnchanged = "unchanged" // no traía nada nuevo
	MemoryInstalled = "installed" // traía algo nuevo y se aceptó
	MemorySkipped   = "skipped"   // traía algo nuevo y no se aceptó: no se trajo
)
