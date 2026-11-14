package ui

import (
	"fmt"
	"strings"

	"copysse/internal/infra/text"
	"copysse/internal/present"
)

func (m *Model) exportView() ([]string, string) {
	e := m.exp
	p := &pane{}
	p.add(stBold.Render(fmt.Sprintf("Exportar %d %s de %s, cuenta %s", len(e.ids), text.Plural(len(e.ids), "sesión", "sesiones"), san(string(m.tool)), san(m.accountName()))), "")
	switch e.step {
	case expOptions:
		m.exportOptionsView(p)
	case expPlanning:
		p.add(m.waiting("Calculando qué se va a exportar…"))
		p.help = "espera…"
	case expReview, expConfirm:
		m.exportReviewView(p)
	case expWriting:
		p.add(m.waiting("Escribiendo el paquete…"))
		p.help = "espera: no se puede cancelar a mitad"
	case expDone:
		p.add(presented(present.ExportResult(e.result), m.w)...)
		p.add("", stWarn.Render("Si lo copias a un USB, bórralo de ahí cuando termines."))
		p.help = "enter volver a Sesiones"
	}
	return m.framed(p, &e.scroll)
}

func (m *Model) exportOptionsView(p *pane) {
	e := m.exp
	opts := []string{
		check(e.withMem) + " Incluir la memoria del proyecto (--with-memory)",
		check(e.withCk) + " Incluir los checkpoints (--with-checkpoints)",
		"Continuar →",
	}
	for i, o := range opts {
		if i == e.optCur {
			p.add(stSel.Render("> " + o))
		} else {
			p.add("  " + o)
		}
	}
	p.add("", stDim.Render("Sesiones: "+san(strings.Join(e.ids, ", "))), stDim.Render("Proyecto: "+san(e.project)))
	p.help = "↑↓ mover · espacio marcar/desmarcar · enter continuar · esc volver"
}

func (m *Model) exportReviewView(p *pane) {
	e := m.exp
	w := m.w
	if e.preview == nil {
		p.add(errLines("✗ ", e.err, w)...)
		p.add("", "Vuelve con esc y revisa las sesiones elegidas (del mismo proyecto).")
		p.help = "esc volver · enter reintentar"
		return
	}
	p.add(presented(present.Preview(e.preview), w)...)
	p.add("")
	p.add(styled(stDim, wrapIndent("CLI: "+m.exportCLI(e.out.Value()), "", w))...)
	if e.step == expReview {
		p.addBottom("")
		if e.err != nil {
			p.addBottom(errLines("✗ ", e.err, w)...)
		}
		p.addBottom(e.out.View())
		p.help = "escribe la ruta del paquete · enter continuar · ↑↓ desplazar · esc opciones"
		return
	}
	m.confirmBottom(p, e.question())
	p.help = "s sí · n/esc volver"
}
