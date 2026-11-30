package app

import "copysse/internal/domain"

// SyncStatus es cómo está un chat aquí frente al servidor (docs/SERVIDOR.md
// §2.4). La app de escritorio lo pinta con las palabras del usuario.
type SyncStatus string

// Estados de un chat.
const (
	SyncUpToDate    SyncStatus = "up_to_date"   // "Al día"
	SyncLocalOnly   SyncStatus = "local_only"   // "Solo aquí"
	SyncServerOnly  SyncStatus = "server_only"  // "Solo en el servidor"
	SyncLocalNewer  SyncStatus = "local_newer"  // "Más nueva aquí"
	SyncServerNewer SyncStatus = "server_newer" // "Más nueva en el servidor"
	SyncDiverged    SyncStatus = "diverged"     // "Se separaron: se guardará como copia aparte"
	// SyncNone: ni aquí ni allí (solo al borrarlo del servidor).
	SyncNone SyncStatus = "not_anywhere"
	// SyncUnknown: no se pudo comparar con este equipo (solo en lo guardado
	// en el servidor: Hub.Stored).
	SyncUnknown SyncStatus = "unknown"
)

// classify aplica la tabla de §2.4. local es el registro de aquí (nil si
// no está), base lo último sincronizado aquí (nil si nunca) y head la última
// versión del servidor (nil si no está). Pura: sin E/S.
//
// La prueba de prefijo usa los bytes de ESTE equipo: la base se mide aquí
// después de subir o de instalar, porque al instalar se reescriben las rutas
// y los bytes ya no son los del equipo que subió.
func classify(local *LogStat, base *domain.SyncBase, head *domain.HubChatRev) SyncStatus {
	switch {
	case local == nil && head == nil:
		return SyncNone
	case local == nil:
		return SyncServerOnly
	case head == nil:
		return SyncLocalOnly
	case base == nil || base.Rev == 0 || base.Rev > head.N:
		// Nunca se sincronizó aquí (o con otra línea: dropStaleBases): igual
		// que el servidor si los bytes son los mismos que subió (mismo
		// equipo); si no, se separaron.
		if local.SHA == head.LogSHA && local.Size == head.LogSize {
			return SyncUpToDate
		}
		return SyncDiverged
	}
	return classifyBase(local, base, head)
}

// classifyBase es classify con los tres lados presentes.
func classifyBase(local *LogStat, base *domain.SyncBase, head *domain.HubChatRev) SyncStatus {
	same := local.Size == base.LogSize && local.SHA == base.LogSHA
	switch {
	case head.N == base.Rev && same:
		return SyncUpToDate
	case head.N == base.Rev:
		return SyncLocalNewer // extiende la base o se reescribió aquí
	case same:
		return SyncServerNewer
	}
	return SyncDiverged
}
