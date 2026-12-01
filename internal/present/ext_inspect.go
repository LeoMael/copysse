package present

import (
	"fmt"
	"strings"

	"copysse/internal/app"
	"copysse/internal/infra/text"
)

// ExtInspect dibuja qué trae un paquete de extensiones y qué ejecuta cada una,
// antes de importarlo. Nada de lo que trae es de fiar: va saneado.
func ExtInspect(b *app.ExtBundle) Lines {
	m := b.Manifest
	out := info(fmt.Sprintf("Paquete de extensiones de %s, creado en %s (%s) el %s", san(string(m.Tool)), san(m.Source.Hostname),
		san(m.Source.OS), m.CreatedAt.Local().Format("2006-01-02 15:04")))
	out = out.add(KindInfo, "Trae "+text.Pluralf(len(b.Items), "%d extensión", "%d extensiones")+". No se ha instalado nada.")
	for _, it := range b.Items {
		out = append(out, bundleItem(it)...)
	}
	if b.Encrypted {
		out = out.add(KindInfo, "Trae valores secretos, cifrados con una frase de paso.")
	}
	out = append(out, ExtWarnings(b.Warnings)...)
	if b.Detail != nil {
		return append(append(out, info("")...), ExtShow(b.Detail)...)
	}
	return out.add(KindInfo, "Para ver una entera: copysse ext inspect "+san(text.QuoteSh(b.Path))+" TIPO:NOMBRE [--file RUTA]")
}

func bundleItem(it app.ExtBundleItem) Lines {
	line := fmt.Sprintf("  %d. %s  %s, %s", it.Index, san(it.Ext.Key), text.Pluralf(it.Files, "%d archivo", "%d archivos"),
		text.HumanSize(it.Ext.Size))
	out := info(line)
	if it.Ext.Description != "" {
		out = out.add(KindInfo, "      "+text.Trunc(san(it.Ext.Description), 160))
	}
	if it.Ext.Plugin {
		out = out.add(KindDanger, "      es también un plugin: ejecutaría código al abrir una sesión, sin usarla; no se instala salvo que se pida")
	}
	for _, c := range it.Code {
		out = out.add(KindWarn, "      ejecuta: "+san(c))
	}
	if len(it.SecretNames) > 0 {
		out = out.add(KindInfo, "      variables con secreto: "+san(strings.Join(it.SecretNames, ", ")))
	}
	return out
}
