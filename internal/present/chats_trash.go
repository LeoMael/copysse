package present

import (
	"errors"
	"fmt"
	"slices"
	"strings"

	"copysse/internal/app"
	"copysse/internal/domain"
	"copysse/internal/infra/text"
)

// TrashPreview dibuja lo que va a la papelera.
func TrashPreview(pv *app.TrashPreview) Lines {
	if len(pv.Chats) == 0 {
		return append(keptLines(pv.Kept), info("No hay nada que mover a la papelera.")...)
	}
	out := info("A la papelera de copysse:")
	for _, r := range pv.Chats {
		out = append(out.add(KindInfo, chatLine(r)), subagentLine(r)...)
	}
	out = append(append(out, totalLine(len(pv.Chats), pv.Size)), keptLines(pv.Kept)...)
	out = out.add(KindInfo, "La memoria del proyecto no se toca. El espacio se libera al vaciar la papelera; pasados 30 días se borra "+
		"al borrar otras o al abrir la app.")
	return append(out, Warnings(pv.Warnings)...)
}

func chatLine(r app.ChatRow) string {
	return fmt.Sprintf("  • %-7s %s  «%s»  %s · %s", r.Chat.Tool, shortID(san(r.Chat.ID)), titleOf(r.Chat.Label()),
		text.HumanSize(r.Chat.Size), when(r.Chat.Used()))
}

// subagentLine son los subagentes que van con r.
func subagentLine(r app.ChatRow) Lines {
	if len(r.Subagents) == 0 {
		return nil
	}
	var ids []string
	for _, id := range r.Subagents {
		ids = append(ids, shortID(san(id)))
	}
	if n := len(ids); n > maxSubagents {
		ids = append(ids[:maxSubagents], fmt.Sprintf("y %d más", n-maxSubagents))
	}
	return info("      con " + text.Pluralf(len(r.Subagents), "%d subagente", "%d subagentes") + ": " + strings.Join(ids, ", "))
}

// maxSubagents es cuántos subagentes se nombran.
const maxSubagents = 8

func keptLines(ks []app.KeptChat) Lines {
	var out Lines
	for _, k := range ks {
		out = out.add(KindInfo, fmt.Sprintf("  (se queda) «%s»: %s", titleOf(k.Row.Chat.Label()), san(k.Err.Error())))
	}
	return out
}

// TrashResult dibuja el resultado de session rm y session prune.
func TrashResult(r *app.TrashResult) Lines {
	if r.Preview.DryRun {
		return info("(simulación: no se movió nada)")
	}
	var out Lines
	for _, e := range r.Moved {
		out = out.add(KindOK, fmt.Sprintf("✓ En la papelera: «%s»  (copysse session trash restore %s)", titleOf(e.Title), e.ID))
	}
	// Lo que cambió después de preguntar: la vista previa no lo decía.
	out = append(out, keptLines(touchedOnly(r.Preview.Kept))...)
	return append(out, expiredLine(r.Expired)...)
}

// touchedOnly son las que se quedan porque cambiaron mientras tanto.
func touchedOnly(ks []app.KeptChat) []app.KeptChat {
	return slices.DeleteFunc(slices.Clone(ks), func(k app.KeptChat) bool { return !errors.Is(k.Err, app.ErrChatTouched) })
}

func expiredLine(n int) Lines {
	if n == 0 {
		return nil
	}
	return info(text.Pluralf(n, "Se borró %d conversación caducada de la papelera.", "Se borraron %d conversaciones caducadas de la papelera."))
}

// TrashList dibuja la papelera.
func TrashList(l *app.TrashList) Lines {
	var out Lines
	for _, e := range l.Entries {
		out = out.add(KindInfo, trashLine(e))
	}
	if len(l.Entries) == 0 {
		out = info("La papelera está vacía.")
	} else {
		out = append(out, totalLine(len(l.Entries), l.Size))
	}
	if l.Expired > 0 {
		out = out.add(KindInfo, text.Pluralf(l.Expired, "%d ya caducó: se borrará", "%d ya caducaron: se borrarán")+
			" otro día, al limpiar o borrar conversaciones o al abrir la app.")
	}
	return append(out, Warnings(l.Warnings)...)
}

func trashLine(e domain.TrashEntry) string {
	out := fmt.Sprintf("  %s  %-7s «%s»  %s · %s", e.ID, e.Tool, titleOf(e.Title), text.HumanSize(e.Size), expiryText(e))
	if p := TrashProblem(e); p != "" {
		out += " · " + p
	}
	return out
}

func expiryText(e domain.TrashEntry) string {
	if e.Expires().IsZero() {
		return "sin fecha: no caduca"
	}
	return "caduca el " + when(e.Expires())
}

// maxTrashPaths es cuántas rutas se nombran de cada clase.
const maxTrashPaths = 3

// TrashProblem dice qué no cuadra en una entrada de la papelera ("" = nada).
func TrashProblem(e domain.TrashEntry) string {
	var out []string
	for _, c := range []struct {
		what  string
		paths []string
	}{{"en su sitio hay ya", e.Check.Conflicts}, {"sigue en su sitio", e.Check.InPlace}, {"falta", e.Check.Missing}} {
		if n := len(c.paths); n > 0 {
			shown := sanAll(c.paths[:min(n, maxTrashPaths)])
			if n > maxTrashPaths {
				shown = append(shown, fmt.Sprintf("y %d más", n-maxTrashPaths))
			}
			out = append(out, c.what+" "+strings.Join(shown, ", "))
		}
	}
	if len(out) == 0 {
		return ""
	}
	return "incompleta (" + strings.Join(out, "; ") + ")"
}

func sanAll(list []string) []string {
	out := make([]string, len(list))
	for i, s := range list {
		out[i] = san(s)
	}
	return out
}

// TrashRestored dibuja el resultado de session trash restore.
func TrashRestored(r *app.TrashRestored) Lines {
	e := r.Entry
	out := Lines(nil).add(KindOK, fmt.Sprintf("✓ Restaurada «%s» (%s, cuenta %s)", titleOf(e.Title), e.Tool, san(r.Account.Name)))
	for _, p := range r.Aside {
		out = out.add(KindWarn, "  En su sitio había otra cosa: lo de la papelera quedó en "+san(p))
	}
	return append(out, Warnings(r.Warnings)...)
}

// TrashEmptyPreview dibuja lo que se borra para siempre.
func TrashEmptyPreview(pv *app.EmptyTrashPreview) Lines {
	if len(pv.Entries)+len(pv.Broken) == 0 {
		return append(info("No hay nada que borrar en la papelera."), Warnings(pv.Warnings)...)
	}
	out := Lines(nil).add(KindDanger, "Se borrarán para siempre:")
	for _, e := range pv.Entries {
		out = out.add(KindInfo, trashLine(e))
	}
	return append(append(out, brokenLines(pv.Broken)...), Warnings(pv.Warnings)...)
}

// brokenLines son las entradas de la papelera que no se pueden leer.
func brokenLines(bs []domain.TrashBroken) Lines {
	var out Lines
	for _, b := range bs {
		out = out.add(KindWarn, fmt.Sprintf("  %s  %s  (no se puede leer: %s)", b.ID, text.HumanSize(b.Size), san(b.Path)))
	}
	return out
}

// brokenDeleted dice cuántas se borraron sin poder leerlas.
func brokenDeleted(bs []domain.TrashBroken) Lines {
	if len(bs) == 0 {
		return nil
	}
	return Lines(nil).add(KindOK, "✓ Papelera: "+text.Pluralf(len(bs), "se borró %d entrada que no se podía leer.", "se borraron %d entradas que no se podían leer."))
}

// TrashEmptied dibuja el resultado de session trash empty.
func TrashEmptied(r *app.EmptyTrashResult) Lines {
	switch {
	case r.Preview.DryRun:
		return info("(simulación: no se borró nada)")
	case len(r.Deleted) == 0:
		return brokenDeleted(r.Broken)
	}
	return append(Lines(nil).add(KindOK, "✓ Papelera: "+text.Pluralf(len(r.Deleted), "se borró %d conversación", "se borraron %d conversaciones")+
		" ("+text.HumanSize(r.Freed)+")."), brokenDeleted(r.Broken)...)
}

// trashPreview dibuja las vistas previas de la papelera (nil si no es una).
func trashPreview(p app.Preview) Lines {
	switch v := p.(type) {
	case *app.TrashPreview:
		return TrashPreview(v)
	case *app.EmptyTrashPreview:
		return TrashEmptyPreview(v)
	}
	return nil
}
