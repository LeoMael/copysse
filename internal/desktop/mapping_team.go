package desktop

import (
	"errors"
	"fmt"

	"copysse/internal/app"
	"copysse/internal/domain"
	"copysse/internal/present"
)

// Conversión de los grupos y de la vista previa de una subida a los DTOs
// del puente, y las pistas de la app para los errores de un grupo.

func teamEntryOf(e app.TeamEntry, targets map[string]string) TeamEntry {
	members := make([]string, 0, len(e.Members))
	for _, m := range e.Members {
		members = append(members, san(m))
	}
	return TeamEntry{Team: san(e.Team), Server: san(e.Server), Target: san(targets[e.Server]), Joined: e.Joined,
		Members: members, Chats: e.Chats, Consent: e.Consent, Error: san(e.Error)}
}

// pushPreviewOf es la vista previa de push --dry-run. Los títulos y los
// primeros mensajes ya llegan tapados del caso de uso; de los posibles
// secretos solo sale el tipo y el recuento (present.SecretCounts).
func pushPreviewOf(pv *app.HubPushPreview) PushPreview {
	out := PushPreview{Server: san(pv.Server.Name), Chats: make([]PreviewChat, 0, len(pv.Chats)), Behind: len(pv.Behind),
		Unchanged: pv.Unchanged, WithMemory: pv.WithMemory, Warnings: lines(present.HubWarnings(pv.Warnings))}
	out.Notes = []Line{}
	if pv.Team {
		out.Team = san(pv.Space)
		out.Notes = lines(present.TeamPushNotes(pv, desktopOpts))
	}
	for _, l := range pv.Chats {
		c := PreviewChat{HubChat: hubChatOf(l), Modified: rfc3339(l.Modified), FirstPrompt: san(l.FirstPrompt),
			Secrets: present.SecretCounts(l.Secrets), SecretLines: domain.SecretTotal(l.Secrets),
			Scrubbed: present.ShareSummary(l.Share)}
		if l.Share != nil {
			c.Unchecked, c.KeptMemory = l.Share.Unchecked, l.Share.KeptMemory
		}
		out.Chats = append(out.Chats, c)
	}
	return out
}

// hintedError es un error del motor con la pista de la app en lugar de la
// orden de la terminal; sigue envolviendo el original (errors.Is).
type hintedError struct {
	msg string
	err error
}

func (e *hintedError) Error() string { return e.msg }
func (e *hintedError) Unwrap() error { return e.err }

// teamHubError cambia las pistas de la terminal de los errores de subir,
// bajar o mirar un grupo por las pantallas de la app.
func teamHubError(err error, team string) error {
	t := san(team)
	switch {
	case err == nil || team == "":
		return err
	case errors.Is(err, app.ErrNoConsent):
		return &hintedError{err: err, msg: fmt.Sprintf("Falta tu consentimiento para compartir conversaciones con el "+
			"grupo %s: ve a Servidor → Grupos → Dar mi consentimiento", t)}
	case errors.Is(err, app.ErrNotConnected):
		return &hintedError{err: err, msg: fmt.Sprintf("Este equipo aún no está en el grupo %s: ve a Servidor → Grupos → Unirme", t)}
	}
	return err
}

// teamError es teamHubError más los errores de crear un grupo que ya existe
// o de unirse a uno que no existe (team init y team join).
func teamError(err error, team string) error {
	t := san(team)
	switch {
	case err == nil:
		return nil
	case errors.Is(err, app.ErrHubExists):
		return &hintedError{err: err, msg: fmt.Sprintf("El grupo %s ya existe en el servidor: entra con «Unirme a un "+
			"grupo» y su frase", t)}
	case errors.Is(err, app.ErrHubMissing):
		return &hintedError{err: err, msg: fmt.Sprintf("El grupo %s todavía no existe en el servidor: lo crea quien lo "+
			"administra, con «Crear grupo»", t)}
	}
	return teamHubError(err, team)
}
