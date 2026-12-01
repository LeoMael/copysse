package desktop

import (
	"fmt"

	"copysse/internal/app"
	"copysse/internal/domain"
)

// confirmDetails añade a la pregunta lo que la pantalla necesita para
// explicarla, de la última vista previa enseñada. Solo lo que esa pregunta
// necesita, y nunca un valor secreto.
func confirmDetails(ev *ConfirmEvent, q domain.Confirmation, reviewed app.Preview) {
	switch q.ID {
	case domain.ConfirmMemory:
		ev.Memory = memoryDetails(reviewed)
	case domain.ConfirmServerChatRm, domain.ConfirmServerExtRm:
		ev.Remove = removeDetails(reviewed)
	case domain.ConfirmTrashEmpty: // también la de extensiones: el mismo id
		ev.Trash = trashDetails(reviewed)
	case domain.ConfirmRunsCode:
		ev.Code = codeDetails(reviewed)
	case domain.ConfirmExtPlugin:
		ev.Code = pluginDetails(reviewed)
	case domain.ConfirmWithSecrets:
		ev.Secrets = secretDetails(reviewed)
	case domain.ConfirmServerStop, app.ConfirmHandoffStop:
		if pv, ok := reviewed.(*app.ServerStopPreview); ok {
			ev.Stop = stopInfoOf(pv)
		}
	case domain.ConfirmNoDeliveryPass, domain.ConfirmKeepNoPass, domain.ConfirmUnverifiedDelivery:
		ev.Delivery = deliveryDetails(reviewed)
	}
}

// memoryDetails es lo que traería la memoria del proyecto (se rellena justo
// antes de preguntar).
func memoryDetails(p app.Preview) *HandoffMemory {
	pv, ok := p.(*app.HandoffBackPreview)
	if !ok || pv.Memory == nil {
		return nil
	}
	return &HandoffMemory{Dir: san(pv.Memory.Dir), Lines: pv.Memory.Lines, Files: sanList(pv.Memory.Files)}
}

func removeDetails(p app.Preview) *ChatRemoveInfo {
	switch pv := p.(type) {
	case *app.ChatRemovePreview:
		return removeInfoOf(pv)
	case *app.ExtRemoteRemovePreview:
		return extRemoveInfoOf(pv)
	}
	return nil
}

// extRemoveInfoOf es removeInfoOf de unas extensiones.
func extRemoveInfoOf(pv *app.ExtRemoteRemovePreview) *ChatRemoveInfo {
	out := &ChatRemoveInfo{Titles: []string{}, OnlyCopy: []string{}, Newer: []string{}, Freed: pv.Freed}
	for _, l := range pv.Items {
		name := san(l.Name)
		out.Titles = append(out.Titles, name)
		switch l.Status {
		case app.SyncServerOnly:
			out.OnlyCopy = append(out.OnlyCopy, name)
		case app.SyncServerNewer, app.SyncDiverged:
			out.Newer = append(out.Newer, name)
		}
	}
	return out
}

func trashDetails(p app.Preview) *TrashEmptyInfo {
	out := &TrashEmptyInfo{Titles: []string{}}
	switch pv := p.(type) {
	case *app.EmptyTrashPreview:
		out.Size = pv.Size
		for _, e := range pv.Entries {
			out.Titles = append(out.Titles, san(e.Title))
		}
		out.Titles = append(out.Titles, brokenTitles(pv.Broken)...)
	case *app.ExtTrashPreview:
		out.Size = pv.Size
		for _, t := range pv.Items {
			out.Titles = append(out.Titles, san(t.Key()))
		}
		out.Titles = append(out.Titles, brokenTitles(pv.Broken)...)
	default:
		return nil
	}
	return out
}

func brokenTitles(bs []domain.TrashBroken) []string {
	var out []string
	for _, b := range bs {
		out = append(out, b.ID+" (no se puede leer)")
	}
	return out
}

// codeDetails es lo que ejecuta cada extensión que se va a instalar.
func codeDetails(p app.Preview) []ExtCode {
	var out []ExtCode
	switch pv := p.(type) {
	case *app.ExtPreview:
		for _, c := range pv.Code {
			out = append(out, ExtCode{Key: san(c.Key), Detail: san(c.Detail)})
		}
	case *app.ExtPullPreview:
		for _, l := range pv.Items {
			for _, c := range l.Code {
				out = append(out, ExtCode{Key: san(l.Key()), Detail: san(c)})
			}
		}
	}
	return out
}

// pluginDetails es lo que las que son plugins ejecutarán solas.
func pluginDetails(p app.Preview) []ExtCode {
	var ls []app.ExtCodeLine
	switch pv := p.(type) {
	case *app.ExtPreview:
		ls = pv.Plugins
	case *app.ExtPullPreview:
		ls = pv.Plugins
	}
	var out []ExtCode
	for _, c := range ls {
		out = append(out, ExtCode{Key: san(c.Key), Detail: san(c.Detail)})
	}
	return out
}

// secretDetails son los nombres de las variables con secreto y, al guardar o al
// subir, el tipo y el recuento de los posibles secretos de cada una.
func secretDetails(p app.Preview) []string {
	switch pv := p.(type) {
	case *app.ExtPreview:
		return append(sanList(pv.SecretNames), sanList(pv.PlainSecrets)...)
	case *app.ExtPushPreview:
		var out []string
		for _, l := range pv.Items {
			for _, c := range l.Secrets {
				out = append(out, fmt.Sprintf("%s: %s (%d)", san(l.Name), san(c.Kind), c.Count))
			}
		}
		return out
	}
	return nil
}

func deliveryDetails(p app.Preview) *DeliveryInfo {
	pv, ok := p.(*app.HubAccountPreview)
	if !ok || pv.Delivery == nil {
		return nil
	}
	d := pv.Delivery
	return &DeliveryInfo{ID: san(d.ID), From: san(d.From.Label()), CreatedAt: rfc3339(d.CreatedAt), Server: san(pv.Server.Name), Tool: string(d.Tool), Account: san(d.Account), Mode: string(d.Mode),
		ExpiresAt: rfc3339(d.ExpiresAt), Keep: d.Keep}
}
