package ui

import (
	"fmt"

	"copysse/internal/domain"
	"copysse/internal/infra/sys"
	"copysse/internal/infra/text"
	"copysse/internal/present"
)

func (m *Model) importView() ([]string, string) {
	im := m.imp
	p := &pane{}
	p.add(stBold.Render("Importar sesiones de "+san(string(m.tool))+" en la cuenta "+san(m.accountName())), "")
	switch im.step {
	case impPath:
		m.importPathView(p)
	case impPlanning:
		p.add(m.waiting("Abriendo y verificando " + san(im.bundle) + "…"))
		p.help = "espera…"
	case impApplying:
		p.add(m.waiting("Importando… (no se corta a mitad para no dejar nada a medias)"))
		p.help = "espera…"
	case impReview, impEditDest, impConfirm:
		p.add(m.importSummary()...)
		m.importReviewBottom(p)
	case impDone:
		p.add(m.importResult()...)
		p.help = "↑↓ desplazar · enter volver"
	}
	return m.framed(p, &im.scroll)
}

func (m *Model) importPathView(p *pane) {
	im := m.imp
	p.add("Escribe la ruta del paquete .copysse (puedes pegarla).",
		stDim.Render("Se descomprime y se verifica en una carpeta temporal que se borra al terminar."),
		stDim.Render("No se escribe nada en la herramienta hasta que confirmes."),
		"", im.path.View())
	if im.inputErr != nil {
		p.add("")
		p.add(errLines("✗ ", im.inputErr, m.w)...)
	}
	p.add("", stDim.Render("Para elegir otra cuenta, vuelve con esc y pulsa c en Sesiones."))
	p.help = "enter abrir · esc volver"
}

// importReviewBottom añade el campo o la confirmación del paso actual.
func (m *Model) importReviewBottom(p *pane) {
	im := m.imp
	switch im.step {
	case impReview:
		p.help = "m p w f d opciones · o otro paquete · ↑↓ · esc salir"
		if im.waitingReview() {
			p.help = "enter importar · " + p.help
		}
	case impEditDest:
		p.addBottom("", stDim.Render("Carpeta del repo en este equipo (vacía = la que diga el paquete):"), im.dest.View())
		p.help = "enter aplicar · esc cancelar"
	case impConfirm:
		c := im.question()
		if c != nil && c.ID == domain.ConfirmApply && im.preview != nil {
			p.addBottom("", stBold.Render(m.importTarget()))
		}
		if c != nil && c.ID == domain.ConfirmDestCwd {
			p.addBottom("", stDim.Render("Si no es la tuya, contesta n y cámbiala con d."))
		}
		m.confirmBottom(p, c)
		p.help = "s sí · n/esc volver al resumen"
	}
}

// importTarget resume adónde va la importación antes de la última pregunta.
func (m *Model) importTarget() string {
	pv := m.imp.preview
	n := len(pv.Manifest.Sessions)
	if pv.Plan != nil && len(pv.Plan.Summary.Sessions) > 0 {
		n = len(pv.Plan.Summary.Sessions)
	}
	dest := ""
	if pv.Plan != nil {
		dest = pv.Plan.Summary.DestCwd
	}
	return fmt.Sprintf("%d %s → cuenta %s, proyecto %s", n, text.Plural(n, "sesión", "sesiones"), san(pv.Account.Name), san(dest))
}

// importSummary: el plan (present.ImportPlan), las opciones y la CLI.
func (m *Model) importSummary() []string {
	im := m.imp
	w := m.w
	l := []string{"Paquete:"}
	l = append(l, wrapIndent(san(im.bundle), "    ", w)...)
	if im.preview == nil {
		if im.err != nil {
			l = append(l, "")
			l = append(l, errLines("✗ ", im.err, w)...)
		}
		l = append(l, "")
		l = append(l, styled(stDim, wrap("Ajusta las opciones (p. ej. f para reemplazar, d para el destino) o pulsa o para elegir otro paquete.", w))...)
		return append(l, m.importOptions()...)
	}
	l = append(l, "")
	l = append(l, presented(present.PreviewWith(im.preview, present.PlanOptions{NoCLIHints: true}), w)...)
	if im.preview.Plan != nil && im.preview.Plan.Summary.DestFromManifest {
		l = append(l, stWarn.Render(">>> Para usar otra carpeta de destino, pulsa d y escribe la del repo en este equipo."))
	}
	l = append(l, m.importOptions()...)
	l = append(l, "")
	return append(l, styled(stDim, wrapIndent("CLI: "+m.importCLI(), "", w))...)
}

func (m *Model) importOptions() []string {
	im := m.imp
	return []string{"", stBold.Render("Opciones"),
		"  m " + check(im.withMem) + " aplicar la memoria del proyecto que trae el paquete (solo si confías en su origen)",
		"  p " + check(im.withCk) + " importar los checkpoints que trae el paquete",
		"  w " + check(!im.noRewrite) + " reescribir las rutas de la sesión a la carpeta de este equipo",
		"  f " + check(im.force) + " reemplazar sesiones que ya existan (con respaldo)",
		"  d     cambiar la carpeta de destino"}
}

// importResult: el informe de present (también el de un fallo a mitad).
func (m *Model) importResult() []string {
	im := m.imp
	if im.result == nil && im.applyErr == nil {
		return nil
	}
	lines := present.ImportResult(im.result, sys.CurrentShell(), im.applyErr)
	return presented(lines, m.w)
}
