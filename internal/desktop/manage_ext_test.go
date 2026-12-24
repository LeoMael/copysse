package desktop

import (
	"context"
	"errors"
	"strings"
	"testing"

	"copysse/internal/app"
	"copysse/internal/domain"
	"copysse/internal/fsplan"
)

// extResolver tiene dos cuentas de claude.
type extResolver struct{ fakeResolver }

func (extResolver) ListAccounts(_ context.Context, tool domain.ToolID) ([]domain.Account, error) {
	return []domain.Account{{Tool: tool, Name: "default", IsDefault: true}, {Tool: tool, Name: "trabajo"}}, nil
}

func extHarness(t *testing.T) *harness {
	h := manageHarness(t)
	h.api.d.Resolver = extResolver{}
	return h
}

func skill(name, account string, scope domain.ExtScope) domain.Extension {
	return domain.Extension{Tool: "claude", Account: account, Kind: domain.ExtSkill, Name: name, Key: domain.ExtKey(domain.ExtSkill, name),
		Origin: domain.OriginUser, Scope: scope, Transfer: domain.TransferFiles, Description: evil, Path: "/s/" + name, Hash: "h", Removable: true}
}

// TestExtList: todas las cuentas de las herramientas con extensiones; lo del
// equipo, una vez; una cuenta ilegible es un aviso.
func TestExtList(t *testing.T) {
	h := extHarness(t)
	h.skill.fav = []domain.ExtRef{{Kind: domain.ExtSkill, Name: "a"}}
	h.ext.list = func(tg app.Target, q app.ExtQuery) (app.ExtList, error) {
		if !q.IncludeInfoOnly || q.Project != "/p" {
			t.Errorf("consulta: %+v", q)
		}
		items := []domain.Extension{skill("a", "", domain.ScopeAccount), skill("comun", tg.Account, domain.ScopeMachine)}
		plugin := skill("ajena", tg.Account, domain.ScopeAccount)
		plugin.Origin, plugin.Transfer, plugin.Removable = domain.OriginPlugin, domain.TransferInfo, false
		return app.ExtList{Tool: tg.Tool, Account: tg.Account, Items: append(items, plugin)}, nil
	}
	inv, err := h.api.ExtList("/p")
	if err != nil || len(inv.Accounts) != 2 || len(inv.Items) != 5 {
		t.Fatalf("inventario: %+v %v", inv, err)
	}
	a, machine, plugin := inv.Items[0], inv.Items[1], inv.Items[2]
	if a.Account != "default" || !a.Favorite || !a.Copyable || !a.Removable || machine.Account != "" || machine.Scope != "machine" || plugin.Copyable || plugin.Removable {
		t.Errorf("filas: %+v", inv.Items)
	}
	clean(t, inv)
	h.ext.list = func(tg app.Target, _ app.ExtQuery) (app.ExtList, error) {
		if tg.Account == "trabajo" {
			return app.ExtList{}, errors.New("no se puede leer " + evil)
		}
		return app.ExtList{}, nil
	}
	if inv, err = h.api.ExtList(""); err != nil || len(inv.Accounts) != 1 || len(inv.Warnings) != 1 || inv.Items == nil {
		t.Errorf("con una ilegible: %+v %v", inv, err)
	}
	clean(t, inv)
	x := skill("a", "default", domain.ScopeAccount)
	h.ext.matrix = func(ts []app.Target) (*app.ExtMatrix, error) {
		if len(ts) != 2 {
			t.Errorf("cuentas: %+v", ts)
		}
		return &app.ExtMatrix{Columns: []app.ExtColumn{{Tool: "claude", Account: "default", Scope: domain.ScopeAccount}, {Tool: "claude", Account: "trabajo"}},
			Rows: []app.ExtMatrixRow{{Key: x.Key, Kind: x.Kind, Name: x.Name, Cells: []app.ExtCell{{State: app.CellSame, Ext: &x}, {State: app.CellMissing}}}}}, nil
	}
	m, err := h.api.ExtMatrix("")
	if err != nil || len(m.Columns) != 2 || m.Rows[0].Cells[0].Item.Account != "default" || m.Rows[0].Cells[1].Item != nil || m.Rows[0].Cells[1].State != "missing" {
		t.Errorf("matriz: %+v %v", m, err)
	}
	if m, err := h.api.ExtMatrix("opencode"); err != nil || m.Rows == nil {
		t.Errorf("sin cuentas: %+v %v", m, err)
	}
}

// TestExtShowAndFavorites: el contenido, plano y saneado; favoritas y papelera.
func TestExtShowAndFavorites(t *testing.T) {
	h := extHarness(t)
	ref := ExtRef{Tool: "claude", Account: "trabajo", Scope: "account", Kind: "skill", Name: "a", Origin: "user"}
	h.skill.show = func(r app.ExtShowRequest) (*app.ExtDetail, error) {
		if r.File != "x.md" || r.Pick.Target.Account != "trabajo" || r.Pick.Scope != domain.ScopeAccount || r.Pick.Refs[0].Name != "a" {
			t.Errorf("petición: %+v", r)
		}
		return &app.ExtDetail{Ext: skill("a", "trabajo", domain.ScopeAccount), Files: []app.ExtFileInfo{{Path: evil}}, Favorite: true,
			Content: &app.ExtContent{Path: "x.md", Text: "# t\n\t" + evil, Redacted: true}, Code: []string{evil}}, nil
	}
	d, err := h.api.ExtShow(ref, "x.md")
	if err != nil || d.Content.Text[:8] != "# t\n    " || !d.Content.Redacted || !d.Item.Favorite || d.Remote != nil || len(d.Code) != 1 {
		t.Fatalf("ver: %+v %v", d, err)
	}
	clean(t, d)
	if fs, err := h.api.ExtFavoriteSet("skill", "a", true); err != nil || len(fs) != 1 || fs[0].Key != "skill:a" {
		t.Errorf("marcar: %+v %v", fs, err)
	}
	for range 2 { // desmarcar dos veces no es un error
		if fs, err := h.api.ExtFavoriteSet("skill", "a", false); err != nil || len(fs) != 0 || fs == nil {
			t.Errorf("desmarcar: %+v %v", fs, err)
		}
	}
	h.skill.trash = []domain.ExtTrashed{{ID: "x-1", Tool: "claude", Kind: domain.ExtSkill, Name: evil, Size: 3, DeletedAt: contentAt}}
	if tr, err := h.api.ExtTrash(); err != nil || tr.Size != 3 || tr.Entries[0].ExpiresAt == "" {
		t.Errorf("papelera: %+v %v", tr, err)
	} else {
		clean(t, tr)
	}
	line := app.HubExtLine{Tool: "claude", Kind: domain.ExtSkill, Name: "a", Rev: 4, Status: app.SyncUnknown, Note: "usa --project"}
	h.skill.remote = func(tg app.HubTarget) (*app.HubExtList, error) {
		return &app.HubExtList{Server: tg.Server, Size: 9, Exts: []app.HubExtLine{line}}, nil
	}
	if l, err := h.api.ExtRemoteList(" vps ", ""); err != nil || l.Server != "vps" || l.Exts[0].Ref != "claude:skill:a@4" || l.Exts[0].Note != "" {
		t.Errorf("servidor: %+v %v", l, err)
	}
	h.skill.remShow = func(_ app.HubTarget, ref, _ string) (*app.ExtDetail, error) {
		x := skill("a", "", "")
		return &app.ExtDetail{Ext: x, Remote: &line}, nil
	}
	if d, err = h.api.ExtRemoteShow("vps", "", "claude:skill:a@4", ""); err != nil || d.Remote.Ref != "claude:skill:a@4" || d.Item.Copyable || d.Item.Removable || d.Content != nil {
		t.Errorf("ver del servidor: %+v %v", d, err)
	}
	if p, err := h.api.DefaultExtExportPath("claude"); err != nil || !strings.HasPrefix(p, "/home/u/extensiones-claude-") {
		t.Errorf("ruta: %q %v", p, err)
	}
}

// TestExtInstallOps: copiar e importar, con lo que ejecutan y los secretos en
// la pregunta de peligro; un fallo a medias dice qué quedó.
func TestExtInstallOps(t *testing.T) {
	h := extHarness(t)
	mine := ExtRef{Tool: "claude", Account: "trabajo", Scope: "account", Kind: "skill", Name: "a", Origin: "user"}
	machine := ExtRef{Tool: "claude", Scope: "machine", Kind: "skill", Name: "m", Origin: "user"}
	var got app.ExtTransferRequest
	pv := &app.ExtPreview{Action: app.ExtActionTransfer, From: &app.ExtEnd{Tool: "claude"}, To: &app.ExtEnd{Tool: "codex"},
		Items: []domain.Extension{skill("a", "trabajo", domain.ScopeAccount)}, Code: []app.ExtCodeLine{{Key: "skill:a", Detail: evil}},
		SecretNames: []string{"TOKEN"}, WithSecrets: true, Plan: &app.ExtInstallPlan{Summary: app.ExtInstallSummary{Items: []app.ExtInstallItem{
			{Key: "skill:a", Action: app.ExtKeep, Cause: app.ExtCauseDiffers}}}}}
	h.ext.transfer = func(ctx context.Context, r app.ExtTransferRequest, c app.Confirmer) (*app.ExtTransferResult, error) {
		got = r
		err := ask(ctx, c, pv, domain.Confirmation{ID: domain.ConfirmRunsCode, Danger: true, Text: "¿Código?"},
			domain.Confirmation{ID: domain.ConfirmWithSecrets, Danger: true, Text: "¿Secretos?"})
		if err != nil {
			return nil, err
		}
		return &app.ExtTransferResult{Preview: pv, Install: &fsplan.Result{}}, errors.New("disco lleno")
	}
	id, err := h.api.StartExtCopy(ExtCopyReq{Refs: []ExtRef{machine, mine}, ToTool: "codex", Replace: true, WithSecrets: true})
	if err != nil {
		t.Fatal(err)
	}
	if js := clean(t, h.ev.next(t, EventReview).payload); !strings.Contains(js, "marca «Reemplazar»") {
		t.Errorf("plan: %s", js)
	}
	q := h.ev.next(t, EventConfirm).payload.(ConfirmEvent)
	if q.Kind != "runs_code" || !q.Danger || len(q.Code) != 1 || q.Code[0].Key != "skill:a" || q.Secrets != nil {
		t.Errorf("código: %+v", q)
	}
	clean(t, q)
	_ = h.api.Answer(id, q.ConfirmID, true)
	if q = h.ev.next(t, EventConfirm).payload.(ConfirmEvent); q.Kind != "with_secrets" || len(q.Secrets) != 1 || q.Secrets[0] != "TOKEN" || q.Code != nil {
		t.Errorf("secretos: %+v", q)
	}
	_ = h.api.Answer(id, q.ConfirmID, true)
	e := h.ev.next(t, EventError).payload.(ErrorEvent)
	if n := strings.Count(clean(t, e), "disco lleno"); n != 1 {
		t.Errorf("a medias: %+v", e)
	}
	if got.From.Account != "trabajo" || got.To.Tool != "codex" || len(got.Select.Refs) != 2 || !got.Install.Replace || !got.Install.WithSecrets {
		t.Errorf("petición: %+v", got)
	}
	other := mine
	other.Account = "default"
	for _, req := range []ExtCopyReq{{ToTool: "codex"}, {Refs: []ExtRef{mine, other}, ToTool: "codex"}, {Refs: []ExtRef{mine}, ToTool: "claude", ToAccount: "trabajo"},
		{Refs: []ExtRef{other}}} {
		if _, err := h.api.StartExtCopy(req); err == nil || cliNames.MatchString(err.Error()) {
			t.Errorf("%+v: %v", req, err)
		}
	}
	h.ext.imp = func(context.Context, app.ExtImportRequest, app.Confirmer) (*app.ExtTransferResult, error) {
		return &app.ExtTransferResult{Preview: pv}, nil
	}
	if _, err := h.api.StartExtImport(ExtImportReq{Path: "/x.copysse", WithSecrets: true}, ""); err == nil {
		t.Error("sin la frase")
	}
	if _, err := h.api.StartExtImport(ExtImportReq{Path: "/x.copysse", WithSecrets: true}, "la frase"); err != nil || h.ext.gotPass != "la frase" {
		t.Errorf("con la frase: %v %q", err, h.ext.gotPass)
	}
	if js := clean(t, h.ev.next(t, EventDone).payload); strings.Contains(js, "la frase") {
		t.Error("la frase cruzó de vuelta")
	}
}

// TestExtExport: sin secretos no hace falta frase; con ellos, una nueva.
func TestExtExport(t *testing.T) {
	h := extHarness(t)
	refs := []ExtRef{{Tool: "claude", Account: "default", Kind: "skill", Name: "a", Origin: "user"}}
	var got app.ExtExportRequest
	h.ext.export = func(_ context.Context, r app.ExtExportRequest, _ app.Confirmer) (*app.ExtExportResult, error) {
		got = r
		return &app.ExtExportResult{Bundle: &app.BundleInfo{Path: r.Output, Size: 5}, Preview: &app.ExtPreview{SecretNames: []string{"TOKEN"}, Encrypted: r.WithSecrets}}, nil
	}
	for _, secrets := range []bool{false, true} {
		if _, err := h.api.StartExtExport(ExtExportReq{Refs: refs, WithSecrets: secrets}, "una frase bien larga"); err != nil {
			t.Fatal(err)
		}
		clean(t, h.ev.next(t, EventDone).payload)
		if got.WithSecrets != secrets || !strings.HasPrefix(got.Output, "/home/u/") || (h.ext.gotPass != "") != secrets {
			t.Errorf("%v: %+v %q", secrets, got, h.ext.gotPass)
		}
	}
	for _, f := range []func() (string, error){
		func() (string, error) { return h.api.StartExtExport(ExtExportReq{}, "") },
		func() (string, error) {
			return h.api.StartExtExport(ExtExportReq{Refs: refs, WithSecrets: true}, "corta")
		},
		func() (string, error) { return h.api.StartExtImport(ExtImportReq{}, "") }, func() (string, error) { return h.api.StartExtRemove(nil) },
		func() (string, error) { return h.api.StartExtTrashRestore(nil) }, func() (string, error) { return h.api.StartExtTrashEmpty(-1) },
		func() (string, error) { return h.api.StartExtPush(ExtPushReq{}) }, func() (string, error) { return h.api.StartExtPush(ExtPushReq{Fav: true}) },
		func() (string, error) { return h.api.StartExtPull(ExtPullReq{}) }, func() (string, error) { return h.api.StartExtRemoteRemove(ExtRemoteRemoveReq{}) },
	} {
		if _, err := f(); err == nil {
			t.Error("una petición imposible se rechaza sin arrancar nada")
		}
	}
}

// TestExtRemoveByAccount: lo de varias cuentas va por cuenta; si se dice que
// no a la segunda, lo primero ya está hecho y se dice.
func TestExtRemoveByAccount(t *testing.T) {
	h := extHarness(t)
	var picks []app.ExtPick
	h.skill.remove = func(ctx context.Context, r app.ExtRemoveRequest, c app.Confirmer) (*app.ExtRemoveResult, error) {
		picks = append(picks, r.Pick)
		if err := ask(ctx, c, &app.ExtRemovePreview{}, domain.Confirmation{ID: domain.ConfirmExtRm, Text: "¿Mover?"}); err != nil {
			return nil, err
		}
		return &app.ExtRemoveResult{Removed: []domain.ExtTrashed{{ID: "x-1", Kind: domain.ExtSkill, Name: "a"}}}, nil
	}
	ref := func(acc, name string) ExtRef {
		return ExtRef{Tool: "claude", Account: acc, Scope: "account", Kind: "skill", Name: name, Origin: "user"}
	}
	id, err := h.api.StartExtRemove([]ExtRef{ref("default", "a"), ref("trabajo", "a"), ref("default", "b")})
	if err != nil {
		t.Fatal(err)
	}
	for _, yes := range []bool{true, false} {
		h.ev.next(t, EventReview)
		_ = h.api.Answer(id, h.ev.next(t, EventConfirm).payload.(ConfirmEvent).ConfirmID, yes)
	}
	e := h.ev.next(t, EventError).payload.(ErrorEvent)
	if js := clean(t, e); !e.Canceled || !strings.Contains(js, "En la papelera: skill:a") || !strings.Contains(js, "Se guarda 30 días") {
		t.Errorf("%s", js)
	}
	if len(picks) != 2 || len(picks[0].Refs) != 2 || picks[1].Target.Account != "trabajo" {
		t.Errorf("por cuenta: %+v", picks)
	}
	h.skill.restore = func(ids []string) ([]domain.ExtTrashed, error) {
		return []domain.ExtTrashed{{ID: "x-1", Kind: domain.ExtSkill, Name: "a", Path: "/s/a"}}, errors.New("ya hay otra")
	}
	_, _ = h.api.StartExtTrashRestore([]string{"x-1", "x-2"})
	if e := h.ev.next(t, EventError).payload.(ErrorEvent); len(e.Lines) != 2 || e.Lines[0].Kind != "ok" {
		t.Errorf("restaurar a medias: %+v", e)
	}
	if h.skill.damaged {
		t.Error("restaurar no devuelve lo dañado")
	}
	// N10: lo que no está como se guardó se dice y se puede devolver.
	h.skill.trash = []domain.ExtTrashed{{ID: "x-3", Kind: domain.ExtSkill, Name: "rota", Damaged: true}, {ID: "x-4", Kind: domain.ExtSkill, Name: "bien"}}
	h.skill.broken = []domain.TrashBroken{{ID: "x-5"}}
	if l, err := h.api.ExtTrash(); err != nil || l.Broken != 1 || l.Entries[0].Problem == "" || l.Entries[1].Problem != "" {
		t.Errorf("papelera: %+v %v", l, err)
	}
	h.skill.restore = func(ids []string) ([]domain.ExtTrashed, error) { return h.skill.trash[:1], nil }
	if _, err := h.api.StartExtTrashRecover([]string{"x-3"}); err != nil {
		t.Fatal(err)
	}
	if h.ev.next(t, EventDone); !h.skill.damaged {
		t.Error("recuperar tiene que devolver lo dañado")
	}
	h.skill.empty = func(ctx context.Context, _ app.ExtTrashEmptyRequest, c app.Confirmer) (*app.ExtTrashEmptyResult, error) {
		pv := &app.ExtTrashPreview{Items: []domain.ExtTrashed{{Kind: domain.ExtSkill, Name: "a"}}, Broken: []domain.TrashBroken{{ID: "x-5"}}, Size: 3}
		return &app.ExtTrashEmptyResult{Preview: pv}, ask(ctx, c, pv, domain.Confirmation{ID: domain.ConfirmExtTrashEmpty, Danger: true})
	}
	id, _ = h.api.StartExtTrashEmpty(3)
	h.ev.next(t, EventReview)
	q := h.ev.next(t, EventConfirm).payload.(ConfirmEvent)
	if q.Trash == nil || q.Trash.Titles[0] != "skill:a" || q.Trash.Titles[1] != "x-5 (no se puede leer)" || q.Trash.Size != 3 {
		t.Errorf("vaciar: %+v", q)
	}
	_ = h.api.Answer(id, q.ConfirmID, true)
	h.ev.next(t, EventDone)
}

// TestExtServerOps: subir, traer y borrar del servidor.
func TestExtServerOps(t *testing.T) {
	h := extHarness(t)
	line := app.HubExtLine{Tool: "claude", Kind: domain.ExtSkill, Name: "a", Rev: 4, Status: app.SyncDiverged, Code: []string{evil},
		Secrets: []domain.SecretCount{{Kind: "Token", Count: 2}}, RunsCode: true}
	only := line
	only.Name, only.Status = "sola", app.SyncServerOnly
	var push app.ExtPushRequest
	h.skill.push = func(ctx context.Context, r app.ExtPushRequest, c app.Confirmer) (*app.ExtPushResult, error) {
		push = r
		pv := &app.ExtPushPreview{Items: []app.HubExtLine{line}, Kept: []app.HubExtLine{only}, Skipped: []app.HubExtLine{line}}
		return &app.ExtPushResult{Pushed: pv.Items, Preview: pv}, ask(ctx, c, pv, domain.Confirmation{ID: domain.ConfirmWithSecrets, Danger: true})
	}
	id, _ := h.api.StartExtPush(ExtPushReq{Server: "vps", Refs: []ExtRef{{Tool: "claude", Account: "trabajo", Kind: "skill", Name: "a"}}, WithSecrets: true})
	clean(t, h.ev.next(t, EventReview).payload)
	q := h.ev.next(t, EventConfirm).payload.(ConfirmEvent)
	if len(q.Secrets) != 1 || q.Secrets[0] != "a: Token (2)" || push.From.Account != "trabajo" || !push.WithSecrets || push.Hub.Server != "vps" || push.Hub.Space != "" {
		t.Errorf("subir: %+v %+v", q, push)
	}
	_ = h.api.Answer(id, q.ConfirmID, true)
	clean(t, h.ev.next(t, EventDone).payload)
	h.skill.pull = func(ctx context.Context, r app.ExtPullRequest, c app.Confirmer) (*app.ExtPullResult, error) {
		if r.Refs[0] != "claude:skill:a@4" || r.All || r.To.Account != "trabajo" {
			t.Errorf("traer: %+v", r)
		}
		pv := &app.ExtPullPreview{Items: []app.HubExtLine{line}, Kept: []app.HubExtLine{only}}
		return &app.ExtPullResult{Installed: pv.Items, Preview: pv}, ask(ctx, c, pv, domain.Confirmation{ID: domain.ConfirmRunsCode, Danger: true, Text: "¿Código?"})
	}
	id, _ = h.api.StartExtPull(ExtPullReq{Server: "vps", Refs: []string{"claude:skill:a@4"}, ToTool: "claude", ToAccount: "trabajo"})
	clean(t, h.ev.next(t, EventReview).payload)
	if q = h.ev.next(t, EventConfirm).payload.(ConfirmEvent); !q.Danger || len(q.Code) != 1 || q.Code[0].Key != "claude:skill:a" {
		t.Errorf("código: %+v", q)
	}
	_ = h.api.Answer(id, q.ConfirmID, true)
	clean(t, h.ev.next(t, EventDone).payload)
	h.skill.remoteRm = func(ctx context.Context, r app.ExtRemoteRemoveRequest, c app.Confirmer) (*app.ExtRemoteRemoveResult, error) {
		pv := &app.ExtRemoteRemovePreview{Items: []app.HubExtLine{line, only}, Freed: 7}
		return &app.ExtRemoteRemoveResult{Removed: pv.Items, Freed: 7, Preview: pv},
			ask(ctx, c, pv, domain.Confirmation{ID: domain.ConfirmServerExtRm, Danger: true})
	}
	id, _ = h.api.StartExtRemoteRemove(ExtRemoteRemoveReq{Server: "vps", Refs: []string{"claude:skill:a@4"}})
	clean(t, h.ev.next(t, EventReview).payload)
	q = h.ev.next(t, EventConfirm).payload.(ConfirmEvent)
	if q.Remove == nil || len(q.Remove.Titles) != 2 || q.Remove.OnlyCopy[0] != "sola" || q.Remove.Newer[0] != "a" || q.Remove.Freed != 7 {
		t.Errorf("borrar: %+v", q)
	}
	_ = h.api.Answer(id, q.ConfirmID, true)
	clean(t, h.ev.next(t, EventDone).payload)
}

// M8, A1 y M7: ver un archivo antes de traerlo, la confirmación de un plugin con
// lo que ejecutará y el alcance de cada fila.
func TestExtInspectPluginScope(t *testing.T) {
	h := extHarness(t)
	x := skill("a", "", "")
	x.Plugin, x.RunsCode, x.Removable = true, true, false
	var got app.ExtInspectRequest
	h.skill.inspect = func(r app.ExtInspectRequest) (*app.ExtBundle, error) {
		got = r
		return &app.ExtBundle{Path: r.Path, Items: []app.ExtBundleItem{{Index: 1, Ext: x, Files: 2, Code: []string{evil}}},
			Detail: &app.ExtDetail{Ext: x, InBundle: true, Code: []string{evil}}}, nil
	}
	b, err := h.api.ExtInspect("/x.copysse", 1, "SKILL.md")
	if err != nil || got.Ref != "1" || got.File != "SKILL.md" || !b.Items[0].Plugin || len(b.Items[0].Code) != 1 || b.Detail == nil ||
		b.Detail.Item.Copyable || b.Detail.Item.Removable {
		t.Fatalf("%+v %+v %v", b, got, err)
	}
	clean(t, b)
	if _, err := h.api.ExtInspect("", 0, ""); err == nil {
		t.Error("sin archivo")
	}
	var req app.ExtTransferRequest
	h.ext.transfer = func(ctx context.Context, r app.ExtTransferRequest, c app.Confirmer) (*app.ExtTransferResult, error) {
		req = r
		pv := &app.ExtPreview{Action: app.ExtActionTransfer, Plugins: []app.ExtCodeLine{{Key: "skill:a", Detail: evil}}}
		return nil, ask(ctx, c, pv, domain.Confirmation{ID: domain.ConfirmExtPlugin, Danger: true})
	}
	id, err := h.api.StartExtCopy(ExtCopyReq{ToTool: "codex", AllowPlugin: true, Refs: []ExtRef{
		{Tool: "claude", Account: "default", Scope: "account", Kind: "skill", Name: "a", Origin: "user"},
		{Tool: "claude", Scope: "machine", Kind: "skill", Name: "a", Origin: "user"}}})
	if err != nil {
		t.Fatal(err)
	}
	h.ev.next(t, EventReview)
	q := h.ev.next(t, EventConfirm).payload.(ConfirmEvent)
	if len(q.Code) != 1 || q.Code[0].Key != "skill:a" {
		t.Errorf("%+v", q)
	}
	clean(t, q)
	_ = h.api.Answer(id, q.ConfirmID, false)
	h.ev.next(t, EventError)
	if r := req.Select.Refs; !req.Install.AllowPlugin || r[0].Scope != domain.ScopeAccount || r[1].Scope != domain.ScopeMachine {
		t.Errorf("%+v", req)
	}
}
