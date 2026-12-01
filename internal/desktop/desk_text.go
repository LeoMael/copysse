package desktop

import (
	"errors"
	"strings"

	"copysse/internal/app"
	"copysse/internal/present"
)

// deskPhrases cambia las frases de present que nombran órdenes u opciones de
// la CLI por lo que hay que hacer en la app. Son frases enteras, escritas por
// copysse: nada de lo que traiga una extensión o una conversación puede
// ocultarse con ellas.
var deskPhrases = strings.NewReplacer(
	"(usa --replace para reemplazarla)", "(marca «Reemplazar» para cambiarla)",
	" (--replace no lo cambia)", "",
	" (elígela con --scope machine)", "",
	"NO se borra al instalarla (--keep)", "NO se borra al instalarla",
	"sigue en el servidor (--keep) hasta", "sigue en el servidor hasta",
	"pediste --with-secrets, pero", "pediste llevar los secretos, pero",
	"al importar usa --with-secrets y la misma frase de paso", "al traerlas marca «Con los secretos» y escribe la misma frase de paso",
	"Si no son secretos, inclúyelas", "Si no son secretos, repítelo marcando «Con los secretos»",
	"(o exporta con --with-secrets)", "(o guárdalas marcando «Con los secretos»)",
	"En el otro equipo: copysse ext import ", "En el otro equipo, ábrelo en Traer: ",
	"Se instala con: copysse ext import", "Elige abajo en qué cuenta se instala.",
	"Se guarda 30 días: copysse ext trash restore ID la devuelve a su sitio.", "Se guarda 30 días en la papelera.",
	"En el otro equipo: copysse pull --account (te pedirá la misma frase de entrega).",
	"En el otro equipo, instálala en Traer: te pedirá la misma frase de entrega.",
	"En el otro equipo, instálala sin frase con copysse v0.4.0", "En el otro equipo, instálala en Traer, sin frase, con copysse v0.4.0",
)

// deskLines son ls sin órdenes ni opciones de la CLI.
func deskLines(ls present.Lines) present.Lines {
	out := make(present.Lines, 0, len(ls))
	for _, l := range ls {
		l.Text = present.WithoutCLIFlags(deskPhrases.Replace(l.Text))
		out = append(out, l)
	}
	return out
}

// reviewLines es un plan para op:review. Los motivos de lo que una limpieza
// deja donde está van con las acciones de la app.
func reviewLines(p app.Preview) present.Lines {
	if pv, ok := p.(*app.TrashPreview); ok {
		shown := *pv
		shown.Kept = make([]app.KeptChat, len(pv.Kept))
		for i, k := range pv.Kept {
			shown.Kept[i] = app.KeptChat{Row: k.Row, Err: errors.New(userMessage(k.Err))}
		}
		p = &shown
	}
	ls := present.PreviewWith(p, desktopOpts)
	for i := range ls {
		ls[i].Text = deskPhrases.Replace(ls[i].Text)
	}
	return ls
}
