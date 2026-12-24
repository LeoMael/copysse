package desktop

import (
	"context"

	"copysse/internal/app"
)

// HandoffService es app.Handoff (docs/SERVIDOR.md §5, fase 3): pasar el
// trabajo al servidor, mirar cómo va y traerlo de vuelta. No usa frases de
// paso: la foto, la conversación y la llave viajan en claro por ssh y se
// borran del servidor al volver.
type HandoffService interface {
	Start(ctx context.Context, req app.HandoffRequest, c app.Confirmer) (*app.HandoffResult, error)
	Status(ctx context.Context, req app.HandoffStatusRequest) ([]app.HandoffLine, error)
	Back(ctx context.Context, req app.HandoffBackRequest, c app.Confirmer) (*app.HandoffBackResult, error)
}

// ServerRunService es app.ServerRuns: usar en el servidor una conversación
// guardada en él.
type ServerRunService interface {
	Run(ctx context.Context, req app.ServerRunRequest, c app.Confirmer) (*app.HandoffResult, error)
}
