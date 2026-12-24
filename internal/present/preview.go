package present

import "copysse/internal/app"

// Preview dibuja cualquier plan que la app pasa a un Reviewer.
func Preview(p app.Preview) Lines { return PreviewWith(p, PlanOptions{}) }

// PreviewWith es Preview con opciones (p. ej. sin pistas de la CLI).
func PreviewWith(p app.Preview, o PlanOptions) Lines {
	if out := trashPreview(p); out != nil {
		return out
	}
	switch v := p.(type) {
	case *app.ExportPreview:
		return ExportPlanWith(v, o)
	case *app.ImportPreview:
		return ImportPlanWith(v, o)
	case *app.AuthPreview:
		return AuthPreview(v)
	case *app.AccountPreview:
		return AccountPreview(v)
	case *app.RCPreview:
		return RCPreview(v)
	case *app.AddManyPreview:
		return AddManyPlan(v)
	case *app.ExtPreview:
		return ExtPlanWith(v, o)
	case *app.SetupPreview:
		return SetupPlan(v.Items)
	}
	return hubPreview(p, o)
}

// hubPreview dibuja las vistas previas del servidor (con NoCLIHints, sin
// nombrar órdenes ni opciones de la CLI: la app las enseña tal cual).
func hubPreview(p app.Preview, o PlanOptions) Lines {
	switch v := p.(type) {
	case *app.HubPushPreview:
		return HubPushPreviewWith(v, o)
	case *app.HubPullPreview:
		return HubPullPreviewWith(v, o)
	case *app.HubAccountPreview:
		return HubAccountPreview(v)
	case *app.ServerPreview:
		return ServerPreview(v)
	case *app.ServerSetupPreview:
		return ServerSetupPreview(v)
	case *app.ServerKeyPreview:
		return ServerKeyPreview()
	case *app.ChatRemovePreview:
		return ChatRemovePreviewWith(v, o)
	case *app.TeamPreview:
		return TeamPreviewWith(v, o)
	case *app.HandoffPreview:
		return HandoffPreviewWith(v, o)
	case *app.HandoffBackPreview:
		return HandoffBackPreviewWith(v, o)
	}
	if out := serverSessionPreview(p, o); out != nil {
		return out
	}
	return extHubPreview(p, o)
}

// serverSessionPreview dibuja las de las sesiones del servidor.
func serverSessionPreview(p app.Preview, o PlanOptions) Lines {
	switch v := p.(type) {
	case *app.ServerStopPreview:
		return ServerStopPreview(v, o)
	case *app.ServerSessionRmPreview:
		return ServerSessionRmPreview(v)
	}
	return connectPreview(p)
}
