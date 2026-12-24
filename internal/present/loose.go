package present

import (
	"fmt"

	"copysse/internal/app"
	"copysse/internal/domain"
	"copysse/internal/infra/text"
)

var looseKinds = map[string]string{domain.LooseChat: "Conversación", domain.LooseSkill: "Extensión", domain.LooseAccount: "Cuenta"}

// LooseName es cómo se enseña algo suelto: su nombre, su título si va sin
// cifrar o, con frase, solo qué es.
func LooseName(x domain.LooseItem) string {
	switch {
	case x.Label != "":
		return "«" + titleOf(x.Label) + "»"
	case x.Title != "":
		return "«" + titleOf(x.Title) + "»"
	}
	return "(sin nombre)"
}

func looseLine(x domain.LooseItem) string {
	line := fmt.Sprintf("  %s  %-12s %s  %s · %s · subida el %s", san(x.ID), looseKinds[x.Kind], LooseName(x),
		lockLabel(x.Mode == domain.LoosePlain), text.HumanSize(x.Size), when(x.CreatedAt))
	if x.By != "" {
		line += " por " + san(x.By)
	}
	if x.ExpiresAt != nil {
		line += " · caduca el " + when(*x.ExpiresAt)
	}
	return line
}

// LooseList dibuja `loose ls`.
func LooseList(r *app.LooseListResult) Lines {
	if len(r.Items) == 0 {
		return info("No hay nada suelto en " + san(r.Server) + ".")
	}
	out := info("Suelto en " + san(r.Server) + ":")
	for _, x := range r.Items {
		out = out.add(KindInfo, looseLine(x))
	}
	return out
}

func loosePushPreview(pv *app.LoosePushPreview, o PlanOptions) Lines {
	out := info(fmt.Sprintf("Servidor %s (%s), suelto:", san(pv.Server.Name), san(pv.Server.Target)))
	if pv.Plain {
		out = out.add(KindDanger, "Van SIN CIFRAR, con su título, su proyecto y quién las subió a la vista.")
	} else {
		out = out.add(KindInfo, "Van cifradas con una frase tuya; en el servidor solo se verá qué son, su fecha y su tamaño.")
	}
	for _, x := range pv.Items {
		out = out.add(KindInfo, fmt.Sprintf("  ↑ %s %s  %s", looseKinds[x.Kind], LooseName(x), text.HumanSize(x.Size)))
	}
	if len(pv.Items) == 0 {
		out = out.add(KindInfo, "  (nada que subir)")
	}
	return append(out, extRest(nil, pv.Skipped, 0, pv.Warnings, o)...)
}

// LoosePush dibuja el resultado de subir algo suelto.
func LoosePush(r *app.LoosePushResult) Lines {
	if r.DryRun {
		return info("(simulación: no se subió nada)")
	}
	var out Lines
	for _, x := range r.Items {
		out = out.add(KindOK, fmt.Sprintf("✓ %s %s subida a %s (%s).", looseKinds[x.Kind], san(x.ID), san(r.Server),
			lockLabel(x.Mode == domain.LoosePlain)))
	}
	if len(r.Items) == 0 {
		return out.add(KindOK, "Nada que subir.")
	}
	return out.add(KindInfo, "En el otro equipo: copysse pull "+san(r.Items[0].ID))
}

func loosePullPreview(pv *app.LoosePullPreview) Lines {
	out := info(fmt.Sprintf("Bajar de %s, suelto:", san(pv.Server.Name)), looseLine(pv.Item))
	return append(out, HubWarnings(pv.Warnings)...)
}

// LoosePull dibuja el resultado de `pull l-ID`.
func LoosePull(r *app.LoosePullResult, sh domain.Shell) Lines {
	switch {
	case r.Chat != nil && r.DryRun:
		return ImportResult(r.Chat, sh, nil)
	case r.Chat != nil:
		out := Lines{{Kind: KindOK, Text: "✓ Conversación instalada."}}
		out = append(out, installLines(r.Chat.Install)...)
		out = append(out, nativeLines(r.Chat.Native)...)
		if r.Chat.Preview != nil {
			out = append(out, ResumeHints(r.Chat.Resume, r.Chat.Preview.Account, sh)...)
		}
		return out
	case r.Ext != nil:
		return ExtInstallResult(r.Ext, nil)
	case r.Auth != nil:
		out := AuthInstallResult(r.Auth)
		if r.Item.Keep {
			return out.add(KindInfo, "Sigue en el servidor (--keep) hasta que caduque.")
		}
		return out.add(KindOK, "✓ Se borró del servidor.")
	}
	return info("(simulación: no se instaló nada)")
}

func looseRemovePreview(pv *app.LooseRemovePreview) Lines {
	out := info(fmt.Sprintf("Servidor %s (%s), suelto", san(pv.Server.Name), san(pv.Server.Target)))
	out = out.add(KindDanger, "Se borrarán del servidor:")
	for _, x := range pv.Items {
		out = out.add(KindInfo, looseLine(x))
	}
	return out.add(KindInfo, "Se liberan "+text.HumanSize(pv.Freed)+".")
}

// LooseRemove dibuja `loose rm`.
func LooseRemove(r *app.LooseRemoveResult) Lines {
	if r.DryRun {
		return info("(simulación: no se borró nada)")
	}
	return Lines{{Kind: KindOK, Text: fmt.Sprintf("✓ %s de %s (%s).", text.Pluralf(len(r.Removed), "%d borrada", "%d borradas"), san(r.Server),
		text.HumanSize(r.Freed))}}
}
