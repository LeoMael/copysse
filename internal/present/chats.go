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
