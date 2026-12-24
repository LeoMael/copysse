package desktop

import (
	"context"
	"errors"
	"strings"

	"copysse/internal/app"
	"copysse/internal/domain"
	"copysse/internal/present"
)

// Servidor → Conversaciones y Estado (DESKTOP_BRIDGE.md, "Ampliación: lo que hay en tu
// servidor"): lo que trabaja allí, lo guardado en cada espacio y borrar del
// servidor una conversación guardada (nunca la de este equipo).

// ServerShow es lo que hay en el servidor server ("" = el único o el de por
// defecto) y en los grupos de este equipo, sin cambiar nada. Lo que no se
// puede leer lleva su error en su bloque y lo demás llega igual.
func (a *API) ServerShow(server string) (ServerContent, error) {
	res, err := a.d.Server.Content.Show(a.base, app.ServerShowRequest{Server: strings.TrimSpace(server)})
	if err != nil {
		return ServerContent{}, userError(err)
	}
	return contentOf(res, a.d.Clock(), a.favorites()), nil
}

// ServerChatVersions son las versiones guardadas de una conversación de ese
// espacio.
func (a *API) ServerChatVersions(ref StoredChatRef) (ChatVersions, error) {
	if ref.Server == "" || ref.ID == "" {
		return ChatVersions{}, errors.New("elige la conversación")
	}
	res, err := a.d.Server.Content.Versions(a.base, app.ServerShowRequest{Server: ref.Server, Team: ref.Team, Space: ref.Space},
		domain.ChatKey(domain.ToolID(ref.Tool), ref.ID))
	if err != nil {
		return ChatVersions{}, userError(teamHubError(err, ref.Team))
	}
	return versionsOf(res), nil
}

// StartChatRemove borra del servidor esas conversaciones, con todas sus
// versiones: op:review con lo que se borra y op:confirm de peligro
// server_chat_rm con ConfirmEvent.Remove. Las de este equipo no se tocan.
func (a *API) StartChatRemove(req ChatRemoveReq) (string, error) {
	if len(req.IDs) == 0 {
		return "", errors.New("elige al menos una conversación")
	}
	r := app.ChatRemoveRequest{Hub: app.HubTarget{Server: req.Server, Space: req.Team, Workspace: req.Space}, IDs: append([]string(nil), req.IDs...)}
	return a.start(func(ctx context.Context, c app.Confirmer) (outcome, error) {
		res, err := a.d.Server.Content.RemoveChats(ctx, r, c)
		if err != nil {
			return outcome{}, teamHubError(err, req.Team)
		}
		return outcome{lines: present.ChatRemoveResult(res)}, nil
	}), nil
}
