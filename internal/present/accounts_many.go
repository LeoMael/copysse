package present

import (
	"fmt"
	"strings"

	"copysse/internal/app"
	"copysse/internal/infra/text"
)

// AddManyPlan dibuja las cuentas que va a crear AddMany.
func AddManyPlan(pv *app.AddManyPreview) Lines {
	if pv == nil {
		return nil
	}
	out := info(text.Pluralf(len(pv.Accounts), "Se va a crear %d cuenta:", "Se van a crear %d cuentas:"))
	for _, p := range pv.Accounts {
		out = append(out.add(KindInfo, ""), AccountPreview(p)...)
	}
	return out
}

// AddManyResult dibuja las cuentas creadas (y las que fallaron) y el paso
// siguiente: iniciar sesión en cada una.
func AddManyResult(r *app.AddManyResult) Lines { return AddManyResultWith(r, PlanOptions{}) }

// AddManyResultWith es AddManyResult con opciones (estilo de las pistas).
func AddManyResultWith(r *app.AddManyResult, o PlanOptions) Lines {
	if r == nil {
		return nil
	}
	var out Lines
	var made []string
	for _, it := range r.Items {
		a := it.Result.Preview.Account
		if it.Err != nil {
			out = out.add(KindError, fmt.Sprintf("No se pudo crear la cuenta %s: %s", san(a.Name), san(it.Err.Error())))
			out = append(out, AddAccountFailure(it.Result)...)
			continue
		}
		made = append(made, san(a.Launcher()))
		out = out.add(KindOK, fmt.Sprintf("Creada la cuenta %s en %s: se abre con `%s`.", san(a.Name), san(a.Home),
			san(a.Launcher())))
		if it.Result.Access != nil {
			out = append(out, accessLine(it.Result.Access, "  "))
		}
	}
	if len(r.ShellFiles) > 0 {
		out = out.add(KindInfo, "Funciones de shell actualizadas: "+sanJoin(r.ShellFiles))
	}
	if len(made) > 0 {
		how := "copysse account login NOMBRE, o importa su archivo de cuenta."
		if o.Hints == HintDesktop {
			how = "ve a " + uiLogin + ", o importa su archivo de cuenta con " + uiReceive + "."
		}
		out = out.add(KindInfo, "", "Siguiente paso: inicia sesión en cada una ("+strings.Join(made, ", ")+"): "+how)
	}
	return out
}
