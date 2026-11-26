package domain

// Lo que sale de este equipo hacia un grupo (docs/SERVIDOR.md §4.3 y
// auditoría A1 y M1 de la fase 2).

// ExtraAccountUUID es la clave de Session.Extra con la cuenta de la
// herramienta que escribió la sesión. Nunca viaja a un grupo.
const ExtraAccountUUID = "account_uuid"

// ShareMarker es lo que queda en un registro en lugar del contenido que no
// sale hacia un grupo (instrucciones, memoria, datos de la cuenta…).
const ShareMarker = "[omitido al compartir con el grupo]"

// Avisos de lo que sale hacia un grupo.
const (
	// WarnTeamScrub: lo que se tapó en los registros (o lo que no se pudo
	// revisar) antes de subir al grupo.
	WarnTeamScrub = "team_scrub"
	// WarnTeamIDClash: el grupo ya tiene una conversación con el id de una
	// de este equipo que no subió este equipo.
	WarnTeamIDClash = "team_id_clash"
	// WarnForeignChat: lo que se baja lo escribió otra persona del grupo.
	WarnForeignChat = "foreign_chat"
)

// ConfirmTeamRepair: confirmar un índice vacío encima de uno ilegible.
const ConfirmTeamRepair = "team_repair"
