package present

import (
	"fmt"

	"copysse/internal/app"
)

// WorkspacePair dibuja `space pair`: el código, o el archivo donde quedó. En la
// app (NoCLIHints) el código va aparte, no en las líneas.
func WorkspacePair(r *app.WorkspacePairResult, path string, o PlanOptions) Lines {
	out := Lines{{Kind: KindOK, Text: fmt.Sprintf("✓ Código para abrir %s de %s en otro equipo. Dura 10 minutos y vale una vez.", san(r.Name), san(r.Server))}}
	switch {
	case path != "":
		out = out.add(KindInfo, "  Está en "+san(path))
	case !o.NoCLIHints:
		out = out.add(KindInfo, "", "    "+r.Code, "")
	}
	where := fmt.Sprintf("  Allí: copysse space open %s --code", san(r.Name))
	if o.NoCLIHints {
		where = "  En el otro equipo: Servidor → Workspaces → Abrir → Tengo un código de otro equipo"
	}
	out = out.add(KindInfo, where)
	return out.add(KindWarn, "! No lo mandes por un chat: con él y con acceso a esa cuenta del servidor se abre el workspace.")
}

// WorkspaceNewRecovery dibuja `space new --recovery-code`: code, o el archivo
// (path) donde quedó.
func WorkspaceNewRecovery(r *app.WorkspaceResult, code, path string) Lines {
	out := WorkspaceNew(r)[:1]
	if path != "" {
		out = out.add(KindInfo, "  Su código de recuperación está en "+san(path))
	} else {
		out = out.add(KindInfo, "  Su código de recuperación, que no se vuelve a enseñar:", "", "    "+code, "")
	}
	return out.add(KindWarn, "! Guárdalo fuera de este equipo: es su frase. Sin él no se abre en otro equipo, y no se puede recuperar.")
}
