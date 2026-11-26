package app

import (
	"context"

	"copysse/internal/domain"
	"copysse/internal/fsplan"
)

// SecretScanner busca posibles secretos en lo que va a salir hacia un grupo
// (infra/secretscan; docs/SERVIDOR.md §4.3). Solo cuenta líneas por tipo:
// nunca devuelve el texto que casó.
type SecretScanner interface {
	ScanSecrets(ctx context.Context, entries []ExportEntry) ([]domain.SecretCount, error)
	// Redact tapa los posibles secretos de un texto que se va a enseñar (el
	// título o el primer mensaje de un chat pueden traer uno).
	Redact(s string) string
}

// ForkResumer es opcional: la orden nativa para seguir una conversación de
// otra persona como rama propia (§4.2), en lugar de reanudarla: la
// herramienta elige el id nuevo y el original no cambia. Como Resumer, no
// cita nada (present.ResumeLine arma la línea).
type ForkResumer interface {
	ForkArgs(acc domain.Account, id string) (argv []string, env []string)
}

// ReasoningDropper es opcional y está DECLARADO PERO NO SE USA (§3): si las
// pruebas reales E7 (Claude) o E8 (Codex) muestran que el razonamiento
// firmado o cifrado de otra cuenta se rechaza al reanudar, el adaptador dará
// aquí la transformación (sobre pathmap.JSONL) que lo quita de los turnos ya
// cerrados, nunca el texto, y la importación en una cuenta distinta de la
// que lo escribió la aplicará con un aviso. Hasta tener esas pruebas, nada
// la llama.
type ReasoningDropper interface {
	DropForeignReasoning() fsplan.Transform
}
