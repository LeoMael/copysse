package present

import (
	"strings"
	"testing"
	"time"

	"copysse/internal/app"
	"copysse/internal/domain"
)

func hubLine() app.HubExtLine {
	return app.HubExtLine{Tool: domain.ToolClaude, Kind: domain.ExtSkill, Name: "revisar" + evil, Description: "d" + evil, Rev: 3, Versions: 2,
		StoredSize: 10, By: domain.Member{Name: "mael", Device: "pc" + evil}, PushedAt: time.Now(), Status: app.SyncServerOnly, RunsCode: true,
		Code: []string{"script a.sh" + evil}, Secrets: []domain.SecretCount{{Kind: "aws", Count: 2}}, Action: app.ExtReplace, Dest: "/x" + evil,
		Note: "nota" + evil}
}

// Las vistas previas y los resultados van saneados y, con NoCLIHints, no
// nombran la CLI.
func TestExtHubLines(t *testing.T) {
	ls := []app.HubExtLine{hubLine()}
	srv := domain.Server{Name: "vps", Target: "u@h"}
	ws := []domain.Warning{{Code: domain.WarnExtKept, Text: "aviso" + evil}}
	acc := domain.Account{Tool: domain.ToolClaude, Name: "default"}
	row := domain.Extension{Tool: domain.ToolClaude, Kind: domain.ExtSkill, Name: "x" + evil, Key: "skill:x" + evil, Path: "/p" + evil}
	trash := []domain.ExtTrashed{{ID: "x-1", Tool: domain.ToolClaude, Kind: domain.ExtSkill, Name: "x" + evil, DeletedAt: time.Now(), Path: "/p" + evil}}
	previews := []app.Preview{
		&app.ExtPushPreview{Server: srv, Account: acc, Items: ls, Kept: ls, Skipped: ls, Unchanged: 1, Warnings: ws},
		&app.ExtPullPreview{Server: srv, Items: ls, Kept: ls, Skipped: ls, UpToDate: 2, Warnings: ws},
		&app.ExtRemoteRemovePreview{Server: srv, Items: ls, Freed: 10, Warnings: ws},
		&app.ExtRemovePreview{Account: acc, Items: []domain.Extension{row}, Warnings: ws},
		&app.ExtTrashPreview{Items: trash, Size: 3},
		&app.ExtTrashPreview{Broken: []domain.TrashBroken{{ID: "x-2", Path: "/p" + evil}}},
		&app.EmptyTrashPreview{Broken: []domain.TrashBroken{{ID: "t-2", Path: "/p" + evil}}},
		&app.ExtPushPreview{Server: srv}, &app.ExtPullPreview{Server: srv}, &app.ExtTrashPreview{},
	}
	for _, p := range previews {
		plain := strings.Join(PreviewWith(p, PlanOptions{NoCLIHints: true}).Strings(), "\n")
		if plain == "" || strings.Contains(plain, "--") || strings.Contains(plain, "copysse ") {
			t.Errorf("%T nombra la CLI o no sale:\n%s", p, plain)
		}
		all := strings.Join(Preview(p).Strings(), "\n")
		if strings.ContainsAny(all, "\x1b‮") {
			t.Errorf("%T sin sanear: %q", p, all)
		}
	}
	for name, out := range map[string]Lines{
		"push":    ExtPushResult(&app.ExtPushResult{Pushed: ls, Kept: ls}),
		"pull":    ExtPullResult(&app.ExtPullResult{Installed: ls, Warnings: ws}),
		"rm":      ExtRemoteRemoveResult(&app.ExtRemoteRemoveResult{Server: "vps", Removed: ls, Warnings: ws}),
		"list":    ExtRemoteTable(&app.HubExtList{Server: "vps", Exts: ls}),
		"vacía":   ExtRemoteTable(&app.HubExtList{Server: "vps"}),
		"borrada": ExtRemoveResult(&app.ExtRemoveResult{Removed: trash}),
		"trash":   ExtTrashTable(&app.ExtTrashList{Items: trash, Warnings: ws}),
		"sin":     ExtTrashTable(&app.ExtTrashList{}),
		"vuelve":  ExtRestoreResult(trash),
		"vaciada": ExtTrashEmptyResult(&app.ExtTrashEmptyResult{Deleted: trash}),
		"fav":     ExtFavorites([]domain.ExtRef{{Kind: domain.ExtSkill, Name: "x" + evil}}),
		"show": ExtShow(&app.ExtDetail{Ext: row, Favorite: true, Code: []string{"c" + evil}, Files: []app.ExtFileInfo{{Path: "f" + evil, Binary: true, Executable: true}},
			Content: &app.ExtContent{Path: "SKILL.md", Text: "uno" + evil + "\n\tdos", Truncated: true, Redacted: true}}),
	} {
		txt := strings.Join(out.Strings(), "\n")
		if txt == "" || strings.ContainsAny(txt, "\x1b‮") {
			t.Errorf("%s: %q", name, txt)
		}
	}
	for _, r := range []Lines{ExtPushResult(&app.ExtPushResult{DryRun: true}), ExtPullResult(&app.ExtPullResult{DryRun: true}),
		ExtRemoteRemoveResult(&app.ExtRemoteRemoveResult{DryRun: true}), ExtRemoveResult(&app.ExtRemoveResult{DryRun: true}),
		ExtTrashEmptyResult(&app.ExtTrashEmptyResult{DryRun: true})} {
		if len(r) != 1 {
			t.Errorf("simulación: %v", r)
		}
	}
}
