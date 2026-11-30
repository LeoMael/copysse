package app

import "copysse/internal/domain"

// Target elige herramienta y cuenta. Account "" = la principal.
type Target struct {
	Tool    domain.ToolID
	Account string
}

// SessionQuery filtra un listado de sesiones.
type SessionQuery struct {
	Cwd              string // carpeta del proyecto; se ignora con All
	All              bool   // todas las sesiones de todos los proyectos
	IncludeArchived  bool
	IncludeSubagents bool
	Limit            int // 0 = sin límite
}

// ExportRequest pide exportar sesiones.
type ExportRequest struct {
	IDs             []string
	Latest          bool   // la sesión más reciente de ProjectCwd
	ProjectCwd      string // carpeta del proyecto (para Latest y para desempatar IDs)
	WithMemory      bool
	WithCheckpoints bool
	NoSubagents     bool
	Output          string // "" = <proyecto>-<fecha>.copysse en la carpeta actual
	// ForTeam: el paquete va a un grupo. Los registros pasan por el filtro
	// del adaptador (ShareScrubber) y el manifiesto no lleva la cuenta.
	ForTeam bool
	// Share: el archivo es para otra persona (session export --share). Los
	// registros pasan por los mismos filtros que hacia un grupo, la memoria y
	// los checkpoints quedan fuera y la vista previa dice lo que se tapa y
	// los posibles secretos.
	Share bool
}

// ImportRequest pide importar un paquete.
type ImportRequest struct {
	// DestCwd es la carpeta del proyecto en este equipo. En la entrada de
	// ImportSessions, "" = la del paquete adaptada a este equipo (pide
	// confirmación). Lo que recibe un ProjectImporter es siempre la ruta
	// física ya resuelta y confirmada por app.
	DestCwd string
	// DestFromManifest lo fija app: DestCwd salió del paquete (no se pasó
	// --cwd) y el usuario la confirmó.
	DestFromManifest bool
	WithMemory       bool
	WithCheckpoints  bool
	Force            bool // reemplazar lo que exista (con respaldo)
	NoRewrite        bool // no traducir rutas dentro de las sesiones
	DryRun           bool // planificar y mostrar sin escribir
}
