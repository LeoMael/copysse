package app

import (
	"context"
	"fmt"

	"copysse/internal/domain"
)

// Qué hacer con las llaves de los workspaces al olvidar un servidor.
const (
	ForgetKeysKeep   = "keep"
	ForgetKeysRemove = "remove"
)

// ServerForgetRequest es `server forget`.
type ServerForgetRequest struct {
	Name string
	Keys string // ForgetKeysKeep o ForgetKeysRemove; "" = preguntarlo
}

// ServerForgetResult es `server forget`.
type ServerForgetResult struct {
	Name         string
	Keys         string // lo que se eligió
	Disconnected bool
	LocalKeys    int // cuántas llaves de workspaces había aquí
}

// Forget quita el servidor de la lista de este equipo y cierra su conexión.
// Nunca toca el servidor. Las llaves de sus workspaces se conservan salvo
// que se diga lo contrario: sin ellas ni la frase, lo guardado no se abre.
func (s *Servers) Forget(ctx context.Context, req ServerForgetRequest, c Confirmer) (*ServerForgetResult, error) {
	if req.Keys != "" && req.Keys != ForgetKeysKeep && req.Keys != ForgetKeysRemove {
		return nil, flagsError("--keys es keep (conservarlas) o remove (borrarlas)", "elige si conservar o borrar las llaves")
	}
	srv, err := s.Resolve(ctx, req.Name)
	if err != nil {
		return nil, err
	}
	if srv.Team != "" {
		return nil, usageHint(srv.Name+" es el servidor del grupo "+srv.Team+": para quitarlo hay que salir del grupo",
			" («copysse server rm "+srv.Name+"»)", StepTeams)
	}
	spaces, err := s.d.Keys.KnownSpaces(ctx, srv.Name)
	if err != nil {
		return nil, err
	}
	res := &ServerForgetResult{Name: srv.Name, Keys: req.Keys, LocalKeys: len(spaces)}
	if res.Keys == "" {
		res.Keys = ForgetKeysKeep
		if len(spaces) > 0 {
			if res.Keys, err = choose(ctx, c, forgetKeysChoice(srv, len(spaces))); err != nil {
				return nil, err
			}
		}
	}
	ask := domain.Confirmation{ID: domain.ConfirmApply, Text: fmt.Sprintf(
		"¿Olvidar %s en este equipo? Lo que hay en el servidor no se toca.", srv.Name)}
	if err := gateAsk(ctx, c, &ServerPreview{Server: srv, Forget: true, KeepKeys: res.Keys == ForgetKeysKeep}, ask); err != nil {
		return nil, err
	}
	return res, s.forget(context.WithoutCancel(ctx), srv, res)
}

func (s *Servers) forget(ctx context.Context, srv domain.Server, res *ServerForgetResult) error {
	if s.d.Conns != nil {
		// Si no se puede cerrar, se cierra sola en un rato: no impide olvidarlo.
		res.Disconnected, _ = s.d.Conns.Disconnect(ctx, srv)
	}
	if res.Keys == ForgetKeysRemove {
		if _, err := s.d.Keys.RemoveServer(ctx, srv.Name); err != nil {
			return fmt.Errorf("borrar las llaves de %s: %w", srv.Name, err)
		}
	}
	return s.d.Repo.RemoveServer(ctx, srv.Name)
}

func forgetKeysChoice(srv domain.Server, n int) domain.Choice {
	return domain.Choice{ID: domain.ChoiceForgetKeys,
		Text: fmt.Sprintf("Este equipo guarda %d de las llaves que abren lo que tienes en %s. ¿Qué hago con ellas?", n, srv.Name),
		Options: []domain.ChoiceOption{
			{ID: ForgetKeysKeep, Label: "Conservarlas", Recommended: true,
				Detail: "si vuelves a conectar este servidor con el mismo nombre, se abre sin la frase"},
			{ID: ForgetKeysRemove, Label: "Borrarlas",
				Detail: "para volver a abrirlo hará falta su frase; sin ella y sin otro equipo, lo guardado se pierde"},
		}}
}
