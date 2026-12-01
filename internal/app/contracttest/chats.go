package contracttest

import (
	"context"
	"os"
	"slices"
	"testing"

	"copysse/internal/app"
	"copysse/internal/domain"
	"copysse/internal/infra/trash"
)

// TestChats comprueba la gestión de conversaciones: la lista rápida nombra
// las mismas que el catálogo, se encuentran por el principio de su id, lo
// que les pertenece está dentro de la cuenta y no es de otra, leer el chat
// pagina con números seguidos, y nada de eso escribe. Con ChatOwner, ir a la
// papelera y volver deja los mismos archivos.
func TestChats(t testing.TB, newTool NewToolFunc) {
	tool, acc, fx := newTool(t)
	cat, ok := app.As[app.ChatCatalog](tool)
	if !ok {
		t.Skip("la herramienta no implementa ChatCatalog")
	}
	before := snapshot(t, watched(acc, fx)...)
	chats := checkChatList(t, cat, acc, fx)
	checkTranscripts(t, tool, acc, chats)
	checkInspect(t, tool, acc, chats)
	owner, owns := app.As[app.ChatOwner](tool)
	if owns {
		checkOwned(t, owner, acc, chats)
	}
	assertUnchanged(t, before, snapshot(t, watched(acc, fx)...), "gestionar conversaciones (leer)")
	if owns {
		checkTrash(t, cat, owner, acc, chats[0])
	}
}

func checkChatList(t testing.TB, cat app.ChatCatalog, acc domain.Account, fx Fixture) []domain.Chat {
	t.Helper()
	list, _, err := cat.ListChats(context.Background(), acc, app.SessionQuery{Cwd: fx.Cwd})
	if err != nil {
		t.Fatalf("ListChats(Cwd): %v", err)
	}
	var out []domain.Chat
	for _, id := range fx.SessionIDs {
		i := slices.IndexFunc(list, func(c domain.Chat) bool { return c.ID == id })
		if i < 0 {
			t.Fatalf("ListChats no da la conversación %s", id)
		}
		checkChat(t, list[i], acc)
		checkFindChats(t, cat, acc, id, true)
		checkFindChats(t, cat, acc, id[:len(id)-1], true)
		out = append(out, list[i])
	}
	checkFindChats(t, cat, acc, unknownSessionID, false)
	checkFindChats(t, cat, acc, "", false)
	return out
}

func checkChat(t testing.TB, c domain.Chat, acc domain.Account) {
	t.Helper()
	if c.Size < c.LogSize || c.LogSize <= 0 || !within(c.Log, acc.Home) || c.Used().IsZero() {
		t.Errorf("ListChats(%s): tamaño %d (registro %d, %s), usada %v", c.ID, c.Size, c.LogSize, c.Log, c.Used())
	}
}

func checkFindChats(t testing.TB, cat app.ChatCatalog, acc domain.Account, ref string, want bool) {
	t.Helper()
	found, err := cat.FindChats(context.Background(), acc, ref)
	if err != nil || (len(found) > 0) != want {
		t.Errorf("FindChats(%q) = %d, %v", ref, len(found), err)
	}
}

func checkTranscripts(t testing.TB, tool app.Tool, acc domain.Account, chats []domain.Chat) {
	t.Helper()
	rd, ok := app.As[app.TranscriptReader](tool)
	if !ok {
		return
	}
	for _, c := range chats {
		all, err := rd.ReadTranscript(context.Background(), acc, c, app.TranscriptPage{})
		if err != nil {
			t.Errorf("ReadTranscript(%s): %v", c.ID, err)
			continue
		}
		if texts := countTexts(t, all.Messages); all.More || all.Total != len(all.Messages) || texts != c.Messages {
			t.Errorf("%s: %d mensajes con texto y la lista dice %d (%+v)", c.ID, texts, c.Messages, all.Total)
		}
	}
}

// countTexts cuenta los mensajes con texto, que tienen que ir numerados.
func countTexts(t testing.TB, ms []domain.ChatMessage) int {
	t.Helper()
	texts := 0
	for i, m := range ms {
		if m.N != i+1 || m.Role == "" || m.Kind == "" {
			t.Errorf("mensaje %d: %+v", i+1, m)
		}
		if m.Kind == domain.MsgText && !m.Sidechain {
			texts++
		}
	}
	return texts
}

func checkInspect(t testing.TB, tool app.Tool, acc domain.Account, chats []domain.Chat) {
	t.Helper()
	in, ok := app.As[app.ChatInspector](tool)
	if !ok {
		return
	}
	for _, c := range chats {
		got, err := in.InspectChat(context.Background(), acc, c)
		if err != nil || got.ID != c.ID || got.Size != c.Size || got.Messages != c.Messages || !got.LastUsed.Equal(c.LastUsed) {
			t.Errorf("InspectChat(%s) = %+v, %v; la lista dice %+v", c.ID, got, err, c)
		}
	}
}

func checkOwned(t testing.TB, owner app.ChatOwner, acc domain.Account, chats []domain.Chat) {
	t.Helper()
	all, err := owner.ChatFiles(context.Background(), acc, chats)
	if err != nil || len(all) != len(chats) {
		t.Fatalf("ChatFiles = %d, %v", len(all), err)
	}
	seen := map[string]string{}
	for i, f := range all {
		id := chats[i].ID
		if f.Log != chats[i].Log || !slices.Contains(f.IDs, id) || !slices.Contains(f.Owned.Paths, f.Log) {
			t.Errorf("ChatFiles(%s) = %+v", id, f)
		}
		for _, p := range f.Owned.Paths {
			if !within(p, acc.Home) || p == acc.Home || seen[p] != "" {
				t.Errorf("ChatFiles(%s): %s no es solo suyo (%s)", id, p, seen[p])
			}
			seen[p] = id
		}
		checkMatches(t, f.Owned.Match, acc)
	}
}

func checkMatches(t testing.TB, ms []app.PurgeMatch, acc domain.Account) {
	t.Helper()
	for _, m := range ms {
		if !within(m.Dir, acc.Home) || m.Prefix == "" {
			t.Errorf("ChatFiles: %+v", m)
		}
	}
}

// checkTrash: con la papelera de verdad, la conversación desaparece de la
// lista y, al restaurarla, vuelve igual.
func checkTrash(t testing.TB, cat app.ChatCatalog, owner app.ChatOwner, acc domain.Account, c domain.Chat) {
	t.Helper()
	ctx := context.Background()
	log, err := os.ReadFile(c.Log)
	if err != nil {
		t.Fatal(err)
	}
	files, err := owner.ChatFiles(ctx, acc, []domain.Chat{c})
	if err != nil {
		t.Fatal(err)
	}
	store := trash.Store{Dir: t.TempDir()}
	es, err := store.Put(ctx, app.TrashPut{Files: files[0], Check: func(context.Context) error { return nil },
		Entry: domain.TrashEntry{ID: "t-20261130-000000-00000001", Tool: acc.Tool, Account: acc.Name, Base: acc.Home, Chat: c.ID}})
	if err != nil {
		t.Fatalf("a la papelera: %v", err)
	}
	checkOwnsPath(t, owner, es[0])
	if found, _ := cat.FindChats(ctx, acc, c.ID); len(found) != 0 {
		t.Errorf("la conversación sigue en la cuenta: %+v", found)
	}
	if _, err := store.Restore(ctx, es[0].ID, acc.Home, false); err != nil {
		t.Fatalf("restaurar: %v", err)
	}
	found, err := cat.FindChats(ctx, acc, c.ID)
	if err != nil || len(found) != 1 || found[0].Size != c.Size || found[0].Title != c.Title {
		t.Errorf("al restaurar: %+v %v; antes %+v", found, err, c)
	}
	if now, err := os.ReadFile(c.Log); err != nil || string(now) != string(log) {
		t.Errorf("el registro cambió: %v", err)
	}
}

// checkOwnsPath: la herramienta reconoce todo lo que se movió, y nada más.
func checkOwnsPath(t testing.TB, owner app.ChatOwner, e domain.TrashEntry) {
	t.Helper()
	for _, f := range e.Files {
		if !owner.OwnsPath(f.Path, false) || owner.OwnsPath(f.Path, true) {
			t.Errorf("OwnsPath(%q) no reconoce lo que da ChatFiles", f.Path)
		}
	}
	for _, l := range e.Lines {
		if !owner.OwnsPath(l.Path, true) {
			t.Errorf("OwnsPath(%q) no reconoce un registro compartido", l.Path)
		}
	}
	for _, bad := range []string{"", ".", "..", "settings.json", "config.toml", "auth.json", "projects", "sessions", "../x", "projects/../settings.json",
		"projects/p/memory", "hooks/x.sh", "skills/x"} {
		if owner.OwnsPath(bad, false) || owner.OwnsPath(bad, true) {
			t.Errorf("OwnsPath(%q) = true", bad)
		}
	}
}
