package present

import (
	"errors"
	"strings"
	"testing"
	"time"

	"copysse/internal/app"
	"copysse/internal/domain"
)

func hostileRow() app.ChatRow {
	c := domain.Chat{Session: domain.Session{Tool: "claude", ID: "aaaaaaaa-1", Title: "T\x1b[2J‮\nx", Cwd: "/p\x07"}, Branch: "r\x1b", Models: []string{"m\u009b"},
		Approx: []string{domain.ApproxMessages}, LastUsed: time.Unix(0, 0), Created: time.Unix(0, 0), Messages: 3, BadLines: 1}
	return app.ChatRow{Chat: c, Account: domain.Account{Name: "default"}, State: domain.ChatOpen, Open: &domain.OpenChat{PID: 1}}
}

// Nada de lo que viene de una conversación llega a la terminal sin sanear.
func TestChatLinesSanitized(t *testing.T) {
	row := hostileRow()
	msgs := []domain.ChatMessage{{N: 1, Role: "user", Kind: "text", Text: "a\x1b]0;x\x07b\tc\r\nd‮"},
		{N: 2, Role: "tool", Kind: domain.MsgToolResult, ToolName: "B\x1b[1m", Text: strings.Repeat("l\x1b\n", 40), Truncated: true, Sidechain: true}}
	entry := domain.TrashEntry{ID: "t-20261130-000000-00000001", Tool: "claude", Title: row.Chat.Title}
	for name, ls := range map[string]Lines{
		"lista": ChatTable(&app.ChatList{Request: app.ChatListRequest{All: true, AllAccounts: true}, Rows: []app.ChatRow{row},
			Processes: []app.AgentProcess{{Tool: "codex", Process: domain.Process{PID: 3, Cwd: "/x\x1b"}}}}),
		"info": ChatInfo(&app.ChatDetail{Row: row, Files: []app.OwnedFile{{Path: "/f\x1b"}}}),
		"chat": Transcript(&app.ChatTranscript{Row: row, Page: domain.Transcript{Messages: msgs, More: true, BadLines: 2}}),
		"papelera": PreviewWith(&app.TrashPreview{Chats: []app.ChatRow{row}, Kept: []app.KeptChat{{Row: row, Err: errors.New("e\x1b")}},
			Warnings: []domain.Warning{{Text: "w\x1b"}}}, PlanOptions{}),
		"movida":     TrashResult(&app.TrashResult{Moved: []domain.TrashEntry{entry}, Preview: &app.TrashPreview{}, Expired: 1}),
		"entradas":   TrashList(&app.TrashList{Entries: []domain.TrashEntry{entry}}),
		"vaciar":     Preview(&app.EmptyTrashPreview{Entries: []domain.TrashEntry{entry}}),
		"restaurada": TrashRestored(&app.TrashRestored{Entry: entry}),
	} {
		if len(ls) == 0 {
			t.Errorf("%s: vacío", name)
		}
		for _, l := range ls {
			if strings.ContainsAny(l.Text, "\x1b\x07‮\r\n\t\u009b") {
				t.Errorf("%s sin sanear: %q", name, l.Text)
			}
		}
	}
	chat := strings.Join(Transcript(&app.ChatTranscript{Page: domain.Transcript{Messages: msgs, More: true}}).Strings(), "\n")
	for _, want := range []string{"[1] Tú", "    d", "… (28 líneas más)", "(recortado)", "(subagente)", "Hay más: --from 3"} {
		if !strings.Contains(chat, want) {
			t.Errorf("falta %q en\n%s", want, chat)
		}
	}
	if out := ChatTable(&app.ChatList{Request: app.ChatListRequest{Open: true}}); out[0].Text != "No hay sesiones." {
		t.Error(out)
	}
	if out := TrashResult(&app.TrashResult{Preview: &app.TrashPreview{DryRun: true}}); !strings.Contains(out[0].Text, "simulación") {
		t.Error(out)
	}
}
