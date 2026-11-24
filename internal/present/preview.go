package present

import "copysse/internal/app"

// Preview dibuja cualquier plan que la app pasa a un Reviewer.
func Preview(p app.Preview) Lines { return PreviewWith(p, PlanOptions{}) }

// PreviewWith es Preview con opciones (p. ej. sin pistas de la CLI).
func PreviewWith(p app.Preview, o PlanOptions) Lines {
	switch v := p.(type) {
	case *app.ExportPreview:
		return ExportPlan(v)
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
	return nil
}
