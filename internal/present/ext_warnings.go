package present

import (
	"copysse/internal/domain"
)

// extWarningText es lo que dice un aviso de extensiones cuando el adaptador
// no da su propio texto.
var extWarningText = map[string]string{
	domain.WarnLossy:        "el destino no tiene equivalente para algo de esta extensión y se pierde",
	domain.WarnSecrets:      "lleva o puede llevar secretos (tokens, claves)",
	domain.WarnRunsCode:     "ejecuta código en tu equipo cuando se usa",
	domain.WarnInfoOnly:     "solo se muestra: no se puede copiar",
	domain.WarnMachineScope: "se instala en el equipo y la verán todas las cuentas",
}

// extWarningLabel es el rótulo de cada aviso de extensiones.
var extWarningLabel = map[string]string{
	domain.WarnLossy:        "Se pierde al traducir",
	domain.WarnSecrets:      "Secretos",
	domain.WarnRunsCode:     "Ejecuta código",
	domain.WarnExtPlugin:    "Plugin",
	domain.WarnInfoOnly:     "Solo se muestra",
	domain.WarnMachineScope: "Compartido por todas las cuentas",
}

// ExtWarnings dibuja los avisos de extensiones (WarnLossy, WarnSecrets,
// WarnRunsCode, WarnInfoOnly y WarnMachineScope, con un rótulo claro; el
// resto, como Warnings). Los secretos y el código que se ejecuta salen como
// KindDanger. Nunca muestra valores: solo el texto del aviso, saneado.
func ExtWarnings(ws []domain.Warning) Lines {
	out := make(Lines, 0, len(ws))
	for _, w := range ws {
		label, ok := extWarningLabel[w.Code]
		if !ok {
			out = append(out, Line{Kind: KindWarn, Text: "Aviso: " + san(w.Text)})
			continue
		}
		msg := w.Text
		if msg == "" {
			msg = extWarningText[w.Code]
		}
		k := KindWarn
		if w.Code == domain.WarnSecrets || w.Code == domain.WarnRunsCode || w.Code == domain.WarnExtPlugin {
			k = KindDanger
		}
		out = append(out, Line{Kind: k, Text: label + ": " + san(msg)})
	}
	return out
}
