package present

import (
	"fmt"
	"strings"
	"text/tabwriter"

	"copysse/internal/app"
	"copysse/internal/domain"
	"copysse/internal/infra/text"
)

// ChatTable dibuja Chats.List. Con todos los proyectos, cada fila lleva
// delante la carpeta; con varias cuentas, la herramienta y la cuenta.
func ChatTable(l *app.ChatList) Lines {
	var out Lines
	if len(l.Rows) == 0 {
		out = info(emptyChats(l.Request))
	} else {
		out = append(infoLines(splitLines(chatRows(l))), totalLine(len(l.Rows), l.Size))
	}
	for _, p := range l.Processes {
		line := fmt.Sprintf("  %s abierto (pid %d), no se sabe con qué conversación", p.Tool, p.PID)
		if p.Cwd != "" {
			line += ", en " + san(p.Cwd)
		}
		out = out.add(KindInfo, line)
	}
	return append(out, Warnings(l.Warnings)...)
}

func emptyChats(req app.ChatListRequest) string {
	if req.Open || req.OlderThan > 0 || req.All {
		return "No hay sesiones."
	}
	return NoSessions
}

func totalLine(n int, size int64) Line {
	return Line{Text: text.Pluralf(n, "%d conversación", "%d conversaciones") + ", " + text.HumanSize(size) + " en total"}
}

func chatRows(l *app.ChatList) string {
	var b strings.Builder
	tw := tabwriter.NewWriter(&b, 0, 0, 2, ' ', 0)
	who := ""
	if l.Request.AllAccounts {
		who = "CUENTA\t"
	}
	fmt.Fprintln(tw, "ID\tFECHA\tTAMAÑO\t\t"+who+"TÍTULO / PRIMER MENSAJE")
	for _, r := range l.Rows {
		label := SessionLabel(r.Chat.Session, LabelWidth)
		if l.Request.All && r.Chat.Cwd != "" {
			label = san(r.Chat.Cwd) + "  " + label
		}
		if who != "" {
			label = fmt.Sprintf("%s:%s\t%s", r.Chat.Tool, san(r.Account.Name), label)
		}
		fmt.Fprintf(tw, "%s\t%s\t%s\t%s\t%s\n", san(r.Chat.ID), when(r.Chat.Used()), text.HumanSize(r.Chat.Size), chatMark(r), label)
	}
	_ = tw.Flush()
	return b.String()
}

// chatMark es el estado de una fila.
func chatMark(r app.ChatRow) string {
	switch {
	case r.State == domain.ChatOpen:
		return "abierta"
	case r.State == domain.ChatHandedOff:
		return "traspasada"
	case r.Chat.Archived:
		return "archivada"
	}
	return ""
}

// ChatInfo dibuja Chats.Info.
func ChatInfo(d *app.ChatDetail) Lines {
	c := d.Row.Chat
	out := info("«"+titleOf(c.Label())+"»", fmt.Sprintf("  %s, cuenta %s, %s", c.Tool, san(d.Row.Account.Name), san(c.ID)))
	out = out.field("Carpeta", c.Cwd).field("Rama", c.Branch)
	out = out.add(KindInfo, "  Último uso: "+when(c.Used())+approx(c, domain.ApproxLastUsed))
	if !c.Created.IsZero() {
		out = out.add(KindInfo, "  Creada: "+when(c.Created))
	}
	out = out.add(KindInfo, fmt.Sprintf("  Mensajes: %d%s", c.Messages, approx(c, domain.ApproxMessages)))
	out = out.field("Modelos", strings.Join(c.Models, ", ")).field("Versiones", strings.Join(c.Versions, ", ")).field("Estado", chatMark(d.Row))
	if c.BadLines > 0 {
		out = out.add(KindWarn, fmt.Sprintf("  Líneas ilegibles: %d", c.BadLines))
	}
	if h := d.Row.Hub; h != nil {
		out = out.add(KindInfo, fmt.Sprintf("  En tu servidor %s (%s), según este equipo: %s", san(h.Server), san(h.Space), StatusLabel(h.Status)))
	}
	out = out.add(KindInfo, "  Ocupa "+text.HumanSize(c.Size)+":")
	for _, f := range d.Files {
		out = out.add(KindInfo, fmt.Sprintf("    %8s  %s", text.HumanSize(f.Size), san(f.Path)))
	}
	return append(out, Warnings(d.Warnings)...)
}

func (l Lines) field(name, v string) Lines {
	if v == "" {
		return l
	}
	return l.add(KindInfo, "  "+name+": "+san(v))
}

func approx(c domain.Chat, field string) string {
	for _, a := range c.Approx {
		if a == field {
			return " (aproximado)"
		}
	}
	return ""
}

// foldLines es cuántas líneas se enseñan de lo que hace una herramienta.
const foldLines = 12

// msgLabels es quién habla en cada mensaje.
var msgLabels = map[string]string{domain.RoleUser: "Tú", domain.RoleAssistant: "Agente", domain.RoleSystem: "Sistema",
	domain.RoleTool: "Herramienta"}

// Transcript dibuja una página del chat, saneada línea a línea.
func Transcript(t *app.ChatTranscript) Lines {
	var out Lines
	for _, m := range t.Page.Messages {
		out = out.add(KindInfo, messageHead(m))
		out = append(append(out, messageBody(m)...), Line{})
	}
	p := t.Page
	if p.BadLines > 0 {
		out = out.add(KindWarn, text.Pluralf(p.BadLines, "Aviso: se saltó %d línea ilegible", "Aviso: se saltaron %d líneas ilegibles"))
	}
	switch n := len(p.Messages); {
	case n == 0:
		out = out.add(KindInfo, "No hay mensajes.")
	case p.More:
		out = out.add(KindInfo, fmt.Sprintf("Hay más: --from %d", p.Messages[n-1].N+1))
	}
	return append(out, Warnings(t.Warnings)...)
}

// ServerTranscript dibuja una página de una conversación guardada en el
// servidor.
func ServerTranscript(t *app.ServerChatTranscript) Lines {
	where := "tu espacio de " + san(t.Server)
	if t.Team {
		where = "el grupo " + san(t.Space) + " (" + san(t.Server) + ")"
	}
	out := info(fmt.Sprintf("«%s», en %s: versión %d, subida el %s por %s", titleOf(t.Chat.Title), where, t.Version.N,
		when(t.Version.PushedAt), san(t.Version.By.Label())), "")
	return append(out, Transcript(&app.ChatTranscript{Page: t.Page})...)
}

func messageHead(m domain.ChatMessage) string {
	head := fmt.Sprintf("[%d] %s", m.N, msgLabels[m.Role])
	switch m.Kind {
	case domain.MsgThinking:
		head += " (pensando)"
	case domain.MsgToolUse, domain.MsgToolResult:
		head = fmt.Sprintf("[%d] %s %s", m.N, map[string]string{domain.MsgToolUse: "→", domain.MsgToolResult: "←"}[m.Kind], san(m.ToolName))
	}
	if m.Sidechain {
		head += " (subagente)"
	}
	if !m.At.IsZero() {
		head += " · " + when(m.At)
	}
	return head
}

// messageBody es el texto, con sangría; lo de las herramientas, plegado.
func messageBody(m domain.ChatMessage) Lines {
	ls := strings.Split(strings.TrimRight(m.Text, "\n"), "\n")
	rest := 0
	if fold := m.Kind == domain.MsgToolUse || m.Kind == domain.MsgToolResult; fold && len(ls) > foldLines {
		ls, rest = ls[:foldLines], len(ls)-foldLines
	}
	var out Lines
	for _, l := range ls {
		out = out.add(KindInfo, "    "+san(strings.ReplaceAll(strings.TrimRight(l, "\r"), "\t", "    ")))
	}
	if rest > 0 {
		out = out.add(KindInfo, text.Pluralf(rest, "    … (%d línea más)", "    … (%d líneas más)"))
	}
	if m.Truncated {
		out = out.add(KindInfo, "    … (recortado)")
	}
	return out
}

// TrashPreview dibuja lo que va a la papelera.
func TrashPreview(pv *app.TrashPreview) Lines {
	if len(pv.Chats) == 0 {
		return append(keptLines(pv.Kept), info("No hay nada que mover a la papelera.")...)
	}
	out := info("A la papelera de copysse:")
	for _, r := range pv.Chats {
		out = out.add(KindInfo, chatLine(r))
	}
	out = append(append(out, totalLine(len(pv.Chats), pv.Size)), keptLines(pv.Kept)...)
	out = out.add(KindInfo, "La memoria del proyecto no se toca. El espacio se libera al vaciar la papelera o a los 30 días.")
	return append(out, Warnings(pv.Warnings)...)
}

func chatLine(r app.ChatRow) string {
	return fmt.Sprintf("  • %-7s %s  «%s»  %s · %s", r.Chat.Tool, shortID(san(r.Chat.ID)), titleOf(r.Chat.Label()),
		text.HumanSize(r.Chat.Size), when(r.Chat.Used()))
}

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
	return append(out, expiredLine(r.Expired)...)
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
	return append(append(out, expiredLine(l.Expired)...), Warnings(l.Warnings)...)
}

func trashLine(e domain.TrashEntry) string {
	return fmt.Sprintf("  %s  %-7s «%s»  %s · caduca el %s", e.ID, e.Tool, titleOf(e.Title), text.HumanSize(e.Size), when(e.Expires()))
}

// TrashRestored dibuja el resultado de session trash restore.
func TrashRestored(r *app.TrashRestored) Lines {
	e := r.Entry
	out := Lines(nil).add(KindOK, fmt.Sprintf("✓ Restaurada «%s» (%s, cuenta %s)", titleOf(e.Title), e.Tool, san(r.Account.Name)))
	return append(append(out, expiredLine(r.Expired)...), Warnings(r.Warnings)...)
}

// TrashEmptyPreview dibuja lo que se borra para siempre.
func TrashEmptyPreview(pv *app.EmptyTrashPreview) Lines {
	if len(pv.Entries) == 0 {
		return append(info("No hay nada que borrar en la papelera."), Warnings(pv.Warnings)...)
	}
	out := Lines(nil).add(KindDanger, "Se borrarán para siempre:")
	for _, e := range pv.Entries {
		out = out.add(KindInfo, trashLine(e))
	}
	return append(out, Warnings(pv.Warnings)...)
}

// TrashEmptied dibuja el resultado de session trash empty.
func TrashEmptied(r *app.EmptyTrashResult) Lines {
	switch {
	case r.Preview.DryRun:
		return info("(simulación: no se borró nada)")
	case len(r.Deleted) == 0:
		return nil
	}
	return Lines(nil).add(KindOK, "✓ Papelera: "+text.Pluralf(len(r.Deleted), "se borró %d conversación", "se borraron %d conversaciones")+
		" ("+text.HumanSize(r.Freed)+").")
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
