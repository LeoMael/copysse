package app

import (
	"context"
	"slices"

	"copysse/internal/domain"
)

// El copysse del servidor al pasar el trabajo.

// auditedCopysse dice si el copysse del servidor lleva las correcciones de la
// auditoría de la fase 3. La versión declarada no basta (se fija al compilar:
// una compilación de desarrollo puede decir cualquiera):
//   - si dice FeatureAudit3, que va compilado en el código, sí;
//   - si no (hasta v0.3.1 no existía), tiene que declarar MinHandoffVersion o
//     posterior y, además, comportarse como el código corregido: rechazar una
//     llave vacía en `handoff clean --keep-auth`. Todas las correcciones
//     entraron en el mismo commit que ese cambio, y el código de antes aceptaba
//     la orden.
//
// Protege de un copysse antiguo, no de un servidor hostil: ese puede responder
// lo que quiera, y pasarle el trabajo ya es fiarse de él.
func (h *Handoff) auditedCopysse(ctx context.Context, s domain.Server, env *handoffEnv) (bool, error) {
	if slices.Contains(env.remote.Features, domain.FeatureAudit3) {
		return true, nil
	}
	if !atLeastCopysse(env.remote.Version, domain.MinHandoffVersion) {
		return false, nil
	}
	return h.d.Link.RefusesEmptyToken(ctx, s, env.bin)
}

// atLeastCopysse: la versión se entiende y es min o posterior (una previa de
// min, no).
func atLeastCopysse(version, min string) bool {
	st := compareCopysse(version, min)
	return st == CopysseCurrent || st == CopysseNewer
}

// needsUpload: no está, es más antiguo que el de aquí o no se sabe.
func needsUpload(c CopysseThere) bool { return c.State != CopysseCurrent && c.State != CopysseNewer }

// copysseWarning avisa en la vista previa de un copysse del servidor que no
// consta al día.
func (env *handoffEnv) copysseWarning() []domain.Warning {
	w := env.there.UpdateWarning()
	if w == "" || env.willInstall {
		return nil
	}
	return []domain.Warning{{Code: domain.WarnCopysseOutdated, Text: w + ": conviene actualizarlo antes de pasar el trabajo"}}
}

// origin es lo que se declara en el traspaso («» si el copysse de allí no lo
// entiende: rechazaría la cabecera).
func (h *Handoff) origin(env *handoffEnv) string {
	if env.remote == nil || !slices.Contains(env.remote.Features, domain.FeatureFrom) {
		return ""
	}
	if l := h.d.Hub.d.Me().Label(); domain.ValidOrigin(l) == nil {
		return l
	}
	return ""
}
