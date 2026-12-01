package app_test

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"

	"copysse/internal/app"
	"copysse/internal/domain"
	"copysse/internal/infra/trash"
	"copysse/internal/tools"
	"copysse/internal/tools/agy"
	"copysse/internal/tools/claude"
	"copysse/internal/tools/codex"
)

// chatWorld es un equipo con dos cuentas de Claude, una de Codex y una de
// agy, con dobles para lo que no es el disco.
type chatWorld struct {
	t       *testing.T
	dir     string
	now     time.Time
	procs   []domain.Process
	procErr error
	recs    []domain.HandoffRecord
	here    []domain.HandoffHere
	sync    map[string]domain.SyncState // espacio → estado
	seen    int                         // cuántas veces se miraron los procesos
	onLook  func(n int)
	ids     int
	store   trash.Store
	chats   *app.Chats
}

const (
	wA    = "aaaaaaaa-0000-4000-8000-000000000001"
	wB    = "bbbbbbbb-0000-4000-8000-000000000002"
	wC    = "cccccccc-0000-4000-8000-000000000003"
	wDup  = "dddddddd-0000-4000-8000-000000000004"
	wCx   = "01a1b71e-f79a-7393-8d25-33bb7f3fe966"
	wAgy  = "eeeeeeee-0000-4000-8000-000000000005"
	wProj = "/w/proj"
)

func newChatWorld(t *testing.T) *chatWorld {
	t.Helper()
	dir, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	for _, k := range []string{"HOME", "USERPROFILE"} {
		t.Setenv(k, filepath.Join(dir, "home"))
	}
	w := &chatWorld{t: t, dir: dir, now: time.Date(2026, 11, 30, 12, 0, 0, 0, time.UTC), sync: map[string]domain.SyncState{},
		store: trash.Store{Dir: filepath.Join(dir, "cfg", "trash")}}
	w.chats = w.build(w.store)
	w.claude("default", wA, wProj, 100*24*time.Hour)
	w.claude("default", wB, wProj, 24*time.Hour)
	w.claude("default", wC, "/otro", 200*24*time.Hour)
	w.claude("default", wDup, wProj, time.Hour)
	w.claude("dos", wDup, wProj, time.Hour)
	w.write("codex/sessions/2026/11/07/rollout-2026-11-07T12-47-02-"+wCx+".jsonl",
		fmt.Sprintf(`{"timestamp":"2026-11-07T12:00:00Z","type":"session_meta","payload":{"id":%q,"cwd":%q,"timestamp":"2026-11-07T12:00:00Z"}}`+"\n", wCx, wProj))
	w.write("agy/antigravity-cli/conversations/"+wAgy+".db", "SQLite")
	return w
}

func (w *chatWorld) build(store trash.Store) *app.Chats {
	w.t.Helper()
	reg, err := tools.New(claude.New(claude.Options{Bin: "claude"}), &codex.Tool{Bin: "codex", UserHome: w.dir}, agy.New())
	if err != nil {
		w.t.Fatal(err)
	}
	return w.buildWith(reg, store)
}

func (w *chatWorld) buildWith(reg app.ToolSource, store trash.Store) *app.Chats {
	w.t.Helper()
	chats, err := app.NewChats(app.ChatsDeps{Tools: reg, Accounts: w, Procs: w, Records: recordList{w}, Here: hereList{w}, Servers: serverList{},
		Keys: keyList{w: w}, State: stateList{w: w},
		Trash: store, Rand: func() string { w.ids++; return fmt.Sprintf("%08x", w.ids) }, Clock: func() time.Time { return w.now }})
	if err != nil {
		w.t.Fatal(err)
	}
	return chats
}

// busyStore es lo mismo sin esperar el candado.
func (w *chatWorld) busyStore() *app.Chats {
	return w.build(trash.Store{Dir: w.store.Dir, Wait: time.Millisecond})
}

func (w *chatWorld) path(rel string) string { return filepath.Join(w.dir, filepath.FromSlash(rel)) }

func (w *chatWorld) write(rel, data string) {
	w.t.Helper()
	p := w.path(rel)
	if err := errors.Join(os.MkdirAll(filepath.Dir(p), 0o700), os.WriteFile(p, []byte(data), 0o600)); err != nil {
		w.t.Fatal(err)
	}
}

func (w *chatWorld) log(acc, id, cwd string) string {
	return "claude-" + acc + "/projects/" + strings.ReplaceAll(cwd, "/", "-") + "/" + id + ".jsonl"
}

func (w *chatWorld) claude(acc, id, cwd string, age time.Duration) {
	w.write(w.log(acc, id, cwd), fmt.Sprintf(`{"type":"user","cwd":%q,"timestamp":%q,"message":{"role":"user","content":"soy %s"}}`+"\n",
		cwd, w.now.Add(-age).Format(time.RFC3339), id[:4]))
}

func (w *chatWorld) exists(rel string) bool {
	_, err := os.Lstat(w.path(rel))
	return err == nil
}

// Dobles de los puertos.

func (w *chatWorld) Resolve(_ context.Context, tool domain.ToolID, name string) (domain.Account, error) {
	accs, _ := w.ListAccounts(context.Background(), tool)
	for _, a := range accs {
		if a.Name == name || name == "" && a.IsDefault {
			return a, nil
		}
	}
	return domain.Account{}, fmt.Errorf("%s: %w", name, app.ErrUnknownAccount)
}

func (w *chatWorld) ListAccounts(_ context.Context, tool domain.ToolID) ([]domain.Account, error) {
	acc := func(name, dir string) domain.Account {
		return domain.Account{Tool: tool, Name: name, Home: w.path(dir), IsDefault: name == "default"}
	}
	if tool == domain.ToolClaude {
		return []domain.Account{acc("default", "claude-default"), acc("dos", "claude-dos")}, nil
	}
	return []domain.Account{acc("default", string(tool))}, nil
}

func (w *chatWorld) Processes(_ context.Context, match func(domain.Process) bool) ([]domain.Process, error) {
	w.seen++
	if w.onLook != nil {
		w.onLook(w.seen)
	}
	return slices.DeleteFunc(slices.Clone(w.procs), func(p domain.Process) bool { return !match(p) }), w.procErr
}

// Dobles de los que chocan por el nombre de sus métodos.
type (
	recordList struct{ w *chatWorld }
	hereList   struct{ w *chatWorld }
	serverList struct{}
	keyList    struct {
		app.SpaceKeys
		w *chatWorld
	}
	stateList struct {
		app.HubState
		w *chatWorld
	}
)

func (r recordList) List(context.Context) ([]domain.HandoffRecord, error) { return r.w.recs, nil }
func (recordList) Save(context.Context, domain.HandoffRecord) error       { return nil }
func (recordList) Remove(context.Context, string) error                   { return nil }
func (h hereList) List(string) ([]domain.HandoffHere, error)              { return h.w.here, nil }
func (serverList) SaveServer(context.Context, domain.Server) error        { return nil }
func (serverList) RemoveServer(context.Context, string) error             { return nil }
func (serverList) ListServers(context.Context) ([]domain.Server, error) {
	return []domain.Server{{Name: "vps"}}, nil
}
func (s stateList) Load(_ context.Context, _, space string) (domain.SyncState, error) {
	return s.w.sync[space], nil
}

func (k keyList) KnownSpaces(context.Context, string) ([]string, error) {
	var out []string
	for name := range k.w.sync {
		out = append(out, name)
	}
	slices.Sort(out)
	return out, nil
}

// synced apunta que id se subió a space con un registro de size bytes.
func (w *chatWorld) synced(space, id string, size int64) {
	w.sync[space] = domain.SyncState{Chats: map[string]*domain.SyncBase{domain.ChatKey(domain.ToolClaude, id): {Rev: 1, LogSize: size}}}
}

func (w *chatWorld) size(rel string) int64 {
	fi, err := os.Stat(w.path(rel))
	if err != nil {
		w.t.Fatal(err)
	}
	return fi.Size()
}

// opened deja abierta la conversación id de la cuenta default con un proceso
// de verdad (este) que se hace pasar por Claude.
func (w *chatWorld) opened(id string) {
	w.write(fmt.Sprintf("claude-default/sessions/%d.json", os.Getpid()), fmt.Sprintf(`{"pid":%d,"sessionId":%q,"cwd":%q}`, os.Getpid(), id, wProj))
	w.procs = append(w.procs, domain.Process{PID: os.Getpid(), Argv: []string{"claude"}, Cwd: wProj})
}

func (w *chatWorld) rm(g app.Confirmer, ids ...string) (*app.TrashResult, error) {
	req := app.TrashRequest{}
	for _, id := range ids {
		req.Refs = append(req.Refs, app.ChatRef{ID: id})
	}
	return w.chats.Remove(context.Background(), req, g)
}

// stamps pone a los manifiestos de la papelera la fecha de su entrada (el
// reloj de la prueba no es el del disco).
func (w *chatWorld) stamps() {
	list, _, err := w.store.List(context.Background())
	for _, e := range list {
		err = errors.Join(err, os.Chtimes(filepath.Join(w.store.Dir, e.ID, "manifest.json"), e.At, e.At))
	}
	if err != nil {
		w.t.Fatal(err)
	}
}

func (w *chatWorld) restore(ref string) (*app.TrashRestored, error) {
	return w.chats.Restore(context.Background(), app.RestoreRequest{Ref: ref})
}

func rowIDs(rows []app.ChatRow) string {
	var out []string
	for _, r := range rows {
		out = append(out, r.Chat.ID[:4])
	}
	return strings.Join(out, " ")
}

func TestChatsList(t *testing.T) {
	w := newChatWorld(t)
	ctx := context.Background()
	for _, c := range []struct {
		req  app.ChatListRequest
		want string
	}{{app.ChatListRequest{All: true}, "dddd bbbb aaaa cccc"}, {app.ChatListRequest{Cwd: wProj}, "dddd bbbb aaaa"},
		{app.ChatListRequest{All: true, OlderThan: 90 * 24 * time.Hour}, "aaaa cccc"},
		{app.ChatListRequest{All: true, Target: app.Target{Account: "dos"}}, "dddd"},
		{app.ChatListRequest{All: true, Target: app.Target{Tool: domain.ToolCodex}}, "01a1"},
		{app.ChatListRequest{All: true, AllAccounts: true, Sort: app.SortCreated}, "dddd dddd bbbb 01a1 aaaa cccc eeee"},
		{app.ChatListRequest{All: true, Open: true}, ""}} {
		if c.req.Cwd != "" && runtime.GOOS == "windows" {
			continue // allí /w/proj no es absoluta
		}
		l, err := w.chats.List(ctx, c.req)
		if err != nil || rowIDs(l.Rows) != c.want || len(l.Warnings) != 0 {
			t.Errorf("%+v: %q %v, quiero %q", c.req, rowIDs(l.Rows), err, c.want)
		}
	}
	for _, bad := range []app.ChatListRequest{{Sort: "x"}, {AllAccounts: true, Target: app.Target{Account: "dos"}}, {OlderThan: -1}} {
		if _, err := w.chats.List(ctx, bad); !errors.Is(err, app.ErrUsage) {
			t.Errorf("%+v: %v", bad, err)
		}
	}
	if l, err := w.chats.List(ctx, app.ChatListRequest{All: true, Sort: app.SortSize}); err != nil || l.Size == 0 {
		t.Error(err)
	}
}

// Estado: abierta gana a traspasada; hub, solo con lo guardado aquí.
func TestChatsState(t *testing.T) {
	w := newChatWorld(t)
	w.opened(wA)
	w.recs = []domain.HandoffRecord{{ID: "h-20261130-0000-0001", Server: "vps", Tool: domain.ToolClaude, Chat: wA},
		{ID: "h-20261130-0000-0002", Server: "vps", Tool: domain.ToolClaude, Chat: wB, Returned: true}}
	w.here = []domain.HandoffHere{{Spec: domain.HandoffSpec{ID: "h-20261130-0000-0003", Tool: domain.ToolClaude, Chat: wC}}}
	w.synced("equipo", wA, 1)
	w.synced("personal", wA, w.size(w.log("default", wA, wProj)))
	w.procs = append(w.procs, domain.Process{PID: 100, PPID: 1, Argv: []string{"node", "/x/@openai/codex/bin/codex.js"}, Cwd: "/w/x"},
		domain.Process{PID: 101, PPID: 100, Argv: []string{"codex"}, Cwd: "/w/x"}, domain.Process{PID: 102, PPID: os.Getpid(), Argv: []string{"claude"}},
		domain.Process{PID: 103, PPID: 1, Argv: []string{"vim"}})
	l, err := w.chats.List(context.Background(), app.ChatListRequest{All: true, AllAccounts: true})
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]app.ChatRow{}
	for _, r := range l.Rows {
		got[r.Account.Name+r.Chat.ID] = r
	}
	a := got["default"+wA]
	if a.State != domain.ChatOpen || a.Open.PID != os.Getpid() || a.Handoff == nil || a.Hub == nil || *a.Hub != (app.ChatHub{Server: "vps", Space: "personal", Status: app.SyncUpToDate}) {
		t.Errorf("A: %+v %+v", a, a.Hub)
	}
	if b := got["default"+wB]; b.State != domain.ChatHandedOff || b.Handoff.Server != "vps" || b.Hub != nil {
		t.Errorf("B: %+v", b)
	}
	if c := got["default"+wC]; c.State != domain.ChatHandedOff || c.Handoff.Server != "" {
		t.Errorf("C: %+v", c)
	}
	// El ayudante de una conocida no sale, y del envoltorio de node y su hijo, uno.
	if len(l.Processes) != 1 || l.Processes[0].PID != 100 || l.Processes[0].Tool != domain.ToolCodex {
		t.Errorf("procesos: %+v", l.Processes)
	}
	w.synced("personal", wA, 1)
	if open, err := w.chats.List(context.Background(), app.ChatListRequest{All: true, AllAccounts: true, Open: true}); err != nil ||
		rowIDs(open.Rows) != "aaaa" || open.Rows[0].Hub.Status != app.SyncLocalNewer || len(open.Processes) != 1 {
		t.Errorf("abiertas: %+v %v", open, err)
	}
}

func TestChatsFind(t *testing.T) {
	w := newChatWorld(t)
	ctx := context.Background()
	for _, ref := range []app.ChatRef{{ID: wA}, {ID: wA[:8]}, {ID: "claude:" + wA}, {ID: wA, Tool: domain.ToolClaude, Account: "default"},
		{ID: wDup, Account: "dos"}, {ID: wCx}, {ID: strings.ToUpper(wCx[:10])}} {
		if d, err := w.chats.Info(ctx, ref); err != nil || len(d.Files) == 0 || d.Row.Chat.Size == 0 {
			t.Errorf("%+v: %v", ref, err)
		}
	}
	for _, ref := range []app.ChatRef{{ID: wDup}, {ID: wA[:7]}, {ID: ""}, {ID: "00000000-no"}, {ID: "codex:" + wA}, {ID: wA, Account: "dos"},
		{ID: strings.Repeat("a", 300)}, {ID: wA, Account: "nadie"}} {
		if _, err := w.chats.Info(ctx, ref); !errors.Is(err, app.ErrUsage) {
			t.Errorf("%+v: %v", ref, err)
		}
	}
	tr, err := w.chats.Show(ctx, app.ChatRef{ID: wA}, app.TranscriptPage{})
	if err != nil || len(tr.Page.Messages) != 1 || tr.Page.Messages[0].Text != "soy aaaa" {
		t.Errorf("%+v %v", tr, err)
	}
	if _, err := w.chats.Show(ctx, app.ChatRef{ID: wAgy}, app.TranscriptPage{}); !errors.Is(err, app.ErrUnsupported) || !errors.Is(err, app.ErrChatUnsupported) {
		t.Errorf("agy: %v", err)
	}
	if _, err := w.chats.Show(ctx, app.ChatRef{ID: wA}, app.TranscriptPage{Limit: -1}); !errors.Is(err, app.ErrUsage) {
		t.Error(err)
	}
	if d, err := w.chats.Info(ctx, app.ChatRef{ID: wAgy}); err != nil || d.Files != nil {
		t.Errorf("agy: %+v %v", d, err)
	}
}

func TestChatsRemoveAndRestore(t *testing.T) {
	w := newChatWorld(t)
	ctx := context.Background()
	log := w.log("default", wA, wProj)
	w.write("claude-default/projects/-w-proj/memory/M.md", "memoria")
	var nc *app.NeedsConfirmation
	if _, err := w.rm(gate(false), wA); !errors.As(err, &nc) || nc.Missing[0].ID != domain.ConfirmSessionRm || nc.Missing[0].Danger || !w.exists(log) {
		t.Fatalf("sin confirmar: %v", err)
	}
	dry, err := w.chats.Remove(ctx, app.TrashRequest{Refs: []app.ChatRef{{ID: wA}}, DryRun: true}, gate(false))
	if err != nil || len(dry.Preview.Chats) != 1 || !w.exists(log) || w.exists("cfg") {
		t.Fatalf("simulación: %+v %v", dry, err)
	}
	w.synced("personal", wB, 1)
	res, err := w.rm(gate(true), wA, wA[:8], wB, wCx)
	if err != nil || len(res.Moved) != 3 || w.exists(log) || w.exists(w.log("default", wB, wProj)) || !w.exists("claude-default/projects/-w-proj/memory/M.md") {
		t.Fatalf("%+v %v", res, err)
	}
	codes := []string{}
	for _, x := range res.Preview.Warnings {
		codes = append(codes, x.Code)
	}
	if !slices.Equal(codes, []string{domain.WarnOnlyCopy, domain.WarnServerCopyKept, domain.WarnOnlyCopy}) {
		t.Errorf("avisos: %+v", res.Preview.Warnings)
	}
	l, err := w.chats.Trash(ctx)
	if err != nil || len(l.Entries) != 3 || l.Size != res.Preview.Size {
		t.Fatalf("%+v %v", l, err)
	}
	for _, bad := range []string{"", "t-", "nada-de-nada", "t-20261130"} {
		if _, err := w.restore(bad); !errors.Is(err, app.ErrUsage) {
			t.Errorf("restore %q: %v", bad, err)
		}
	}
	w.claude("default", wB, wProj, time.Hour)
	if _, err := w.restore(wB); !errors.Is(err, app.ErrTrashConflict) {
		t.Errorf("no se pisa: %v", err)
	}
	if r, err := w.restore(wA[:8]); err != nil || r.Account.Name != "default" || !w.exists(log) {
		t.Errorf("%+v %v", r, err)
	}
	if r, err := w.restore(res.Moved[2].ID); err != nil || r.Entry.Chat != wCx {
		t.Errorf("%+v %v", r, err)
	}
}

// Lo que no se puede mover: todo o nada.
func TestChatsRemoveRejects(t *testing.T) {
	rejected := func(name string, w *chatWorld, want error, ids ...string) {
		t.Helper()
		if _, err := w.rm(gate(true), ids...); !errors.Is(err, want) {
			t.Errorf("%s: %v, quiero %v", name, err, want)
		}
		if !w.exists(w.log("default", wA, wProj)) || !w.exists(w.log("default", wB, wProj)) || w.exists("cfg") {
			t.Errorf("%s: se movió algo", name)
		}
	}
	w := newChatWorld(t)
	rejected("ninguna", w, app.ErrUsage)
	rejected("ambigua", w, app.ErrUsage, wA, wDup)
	rejected("inexistente", w, app.ErrUsage, wA, "00000000-0000")
	rejected("sin soporte", w, app.ErrUnsupported, wA, wAgy)
	for _, r := range []domain.HandoffRecord{{}, {Kept: true}, {Returned: true}} {
		r.Tool, r.Chat, r.ID, r.Server = domain.ToolClaude, wA, "h-20261130-0000-0001", "vps"
		w.recs = []domain.HandoffRecord{r}
		rejected("traspasada", w, app.ErrChatHandedOff, wB, wA)
	}
	w.recs, w.here = nil, []domain.HandoffHere{{Spec: domain.HandoffSpec{Tool: domain.ToolClaude, Chat: wA}}}
	rejected("llegó aquí", w, app.ErrChatHandedOff, wA)
	w.here, w.procErr = nil, errors.New("sin procesos")
	rejected("no se puede mirar", w, w.procErr, wA)
	w.procErr = nil
	w.procs = []domain.Process{{PID: 5, Argv: []string{"claude"}, Cwd: wProj}}
	rejected("un claude en su carpeta", w, app.ErrChatOpen, wA)
	w.procs[0].Cwd = ""
	rejected("un claude sin carpeta conocida", w, app.ErrChatOpen, wA)
	w.procs = []domain.Process{{PID: 5, Argv: []string{"codex"}}}
	rejected("un codex del que no se sabe nada", w, app.ErrChatOpen, wCx)
	w.procs = nil
	w.opened(wA)
	rejected("abierta", w, app.ErrChatOpen, wB, wA)
	if _, err := w.rm(nil, wB); !errors.Is(err, app.ErrMisconfig) {
		t.Error(err)
	}
}

// Se abre entre la vista previa y el borrado, o con todo ya movido: no se
// mueve nada, y lo de las anteriores vuelve a su sitio.
func TestChatsRemoveRaces(t *testing.T) {
	for look := 1; look <= 12; look++ {
		w := newChatWorld(t)
		hit := false
		w.onLook = func(n int) {
			if n == look {
				hit = true
				w.opened(wB)
			}
		}
		_, err := w.rm(gate(true), wA, wB)
		if !hit {
			if look < 7 {
				t.Errorf("solo se miró %d veces", look-1)
			}
			break
		}
		if !errors.Is(err, app.ErrChatOpen) || !w.exists(w.log("default", wA, wProj)) || !w.exists(w.log("default", wB, wProj)) {
			t.Errorf("al mirar por %d.ª vez: %v", look, err)
		}
		if l, _, _ := w.store.List(context.Background()); len(l) != 0 {
			t.Errorf("quedó en la papelera: %+v", l)
		}
	}
	w := newChatWorld(t)
	w.onLook = func(n int) { // se traspasa justo antes de mover
		if n == 4 {
			w.recs = []domain.HandoffRecord{{Tool: domain.ToolClaude, Chat: wA, Server: "vps"}}
		}
	}
	if _, err := w.rm(gate(true), wA); !errors.Is(err, app.ErrChatHandedOff) || !w.exists(w.log("default", wA, wProj)) {
		t.Error(err)
	}
}

func TestChatsPrune(t *testing.T) {
	w := newChatWorld(t)
	ctx := context.Background()
	req := app.PruneRequest{List: app.ChatListRequest{All: true, AllAccounts: true, OlderThan: 10 * 24 * time.Hour}}
	if _, err := w.chats.Prune(ctx, app.PruneRequest{}, gate(true)); !errors.Is(err, app.ErrUsage) {
		t.Error(err)
	}
	w.recs = []domain.HandoffRecord{{Tool: domain.ToolClaude, Chat: wC, Server: "vps"}}
	old := w.now.Add(-time.Hour * 24 * 365)
	if err := os.Chtimes(w.path("agy/antigravity-cli/conversations/"+wAgy+".db"), old, old); err != nil {
		t.Fatal(err)
	}
	dry := req
	dry.DryRun = true
	res, err := w.chats.Prune(ctx, dry, gate(false))
	if err != nil || rowIDs(res.Preview.Chats) != "01a1 aaaa" || len(res.Preview.Kept) != 2 || !w.exists(w.log("default", wA, wProj)) {
		t.Fatalf("%+v %v", res.Preview, err)
	}
	res, err = w.chats.Prune(ctx, req, gate(true))
	if err != nil || len(res.Moved) != 2 || w.exists(w.log("default", wA, wProj)) || !w.exists(w.log("default", wB, wProj)) || !w.exists(w.log("default", wC, "/otro")) {
		t.Fatalf("%+v %v", res, err)
	}
	if res, err = w.chats.Prune(ctx, req, gate(false)); err != nil || len(res.Moved) != 0 {
		t.Errorf("sin nada que mover no pregunta: %v", err)
	}
}

func TestChatsTrashExpiryAndEmpty(t *testing.T) {
	w := newChatWorld(t)
	ctx := context.Background()
	if _, err := w.rm(gate(true), wA); err != nil {
		t.Fatal(err)
	}
	w.stamps()
	w.now = w.now.Add(domain.TrashTTL - time.Hour)
	if res, err := w.rm(gate(true), wB); err != nil || res.Expired != 0 {
		t.Fatalf("%+v %v", res, err)
	}
	w.stamps()
	w.now = w.now.Add(2 * time.Hour)
	// Mirar no borra lo caducado, por muchas veces que se mire.
	for range 3 {
		if l, err := w.chats.Trash(ctx); err != nil || l.Expired != 1 || len(l.Entries) != 2 {
			t.Fatalf("%+v %v", l, err)
		}
	}
	// El primer rm la ve caducada; el de un día después la borra.
	if res, err := w.rm(gate(true), wC); err != nil || res.Expired != 0 {
		t.Fatalf("%+v %v", res, err)
	}
	w.stamps()
	w.now = w.now.Add(domain.TrashGrace)
	if res, err := w.rm(gate(true), wCx); err != nil || res.Expired != 1 {
		t.Fatalf("%+v %v", res, err)
	}
	w.stamps()
	for _, id := range []string{wC, wCx} {
		if _, err := w.restore(id); err != nil {
			t.Fatal(err)
		}
	}
	if l, err := w.chats.Trash(ctx); err != nil || len(l.Entries) != 1 || l.Entries[0].Chat != wB {
		t.Fatalf("%+v %v", l, err)
	}
	var nc *app.NeedsConfirmation
	if _, err := w.chats.EmptyTrash(ctx, app.EmptyTrashRequest{}, gate(true)); !errors.As(err, &nc) || !nc.Missing[0].Danger || nc.Missing[0].ID != domain.ConfirmTrashEmpty {
		t.Fatalf("-y no basta: %v", err)
	}
	ok := gate(false, domain.ConfirmTrashEmpty)
	if r, err := w.chats.EmptyTrash(ctx, app.EmptyTrashRequest{OlderThan: 48 * time.Hour}, ok); err != nil || len(r.Deleted) != 0 {
		t.Errorf("reciente: %+v %v", r, err)
	}
	if r, err := w.chats.EmptyTrash(ctx, app.EmptyTrashRequest{DryRun: true}, gate(false)); err != nil || len(r.Preview.Entries) != 1 || len(r.Deleted) != 0 {
		t.Errorf("simulación: %+v %v", r, err)
	}
	if r, err := w.chats.EmptyTrash(ctx, app.EmptyTrashRequest{}, ok); err != nil || len(r.Deleted) != 1 || r.Freed == 0 {
		t.Errorf("%+v %v", r, err)
	}
	if l, err := w.chats.Trash(ctx); err != nil || len(l.Entries) != 0 {
		t.Errorf("%+v %v", l, err)
	}
	// Una caducada que aún no se borró se puede restaurar.
	if _, err := w.rm(gate(true), wC); err != nil {
		t.Fatal(err)
	}
	w.now = w.now.Add(2 * domain.TrashTTL)
	if r, err := w.restore(wC); err != nil || r.Entry.Chat != wC || !w.exists(w.log("default", wC, "/otro")) {
		t.Errorf("%+v %v", r, err)
	}
}

func TestNewChatsDeps(t *testing.T) {
	if _, err := app.NewChats(app.ChatsDeps{}); !errors.Is(err, app.ErrMisconfig) {
		t.Error(err)
	}
}
