package present

import (
	"errors"
	"flag"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"copysse/internal/app"
	"copysse/internal/domain"
	"copysse/internal/fsplan"
)

// sep separa bloques en los golden.
var sep = Line{Text: "----"}

var update = flag.Bool("update", false, "reescribir los archivos golden de testdata")

func TestMain(m *testing.M) {
	time.Local = time.UTC // las fechas se muestran en hora local
	os.Exit(m.Run())
}

// golden compara las líneas con testdata/<name>.golden.
func golden(t *testing.T, name string, lines Lines) {
	t.Helper()
	got := Join(lines)
	path := filepath.Join("testdata", name+".golden")
	if *update {
		if err := os.WriteFile(path, []byte(got), 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}
	want, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("%v (ejecuta go test -update)", err)
	}
	if got != string(want) {
		t.Errorf("%s distinto:\n--- obtenido\n%s--- esperado\n%s", name, got, want)
	}
}

// evil lleva una secuencia de escape y un override bidi: nunca debe llegar a la salida.
const evil = "\x1b[2Jhola\u202emal"

var t0 = time.Date(2026, 11, 13, 10, 30, 0, 0, time.UTC)

func sessions() []domain.Session {
	return []domain.Session{
		{Tool: domain.ToolClaude, ID: "aaaa-1111", Title: "Arreglar el login", Size: 2048, ModTime: t0, Cwd: "/home/u/repo"},
		{Tool: domain.ToolClaude, ID: "bbbb-2222", FirstPrompt: evil, Size: 3 << 20, ModTime: t0.Add(-time.Hour), Running: true, Cwd: "/home/u/otro"},
	}
}

func TestSessionsTable(t *testing.T) {
	golden(t, "sessions", SessionsTable(&app.SessionList{Sessions: sessions()}))
	golden(t, "sessions_all", SessionsTable(&app.SessionList{Sessions: sessions(), Query: app.SessionQuery{All: true}}))
	if got := SessionsTable(&app.SessionList{}); len(got) != 1 || got[0].Text != NoSessions {
		t.Errorf("vacía = %v", got)
	}
}

func importPreview() *app.ImportPreview {
	return &app.ImportPreview{
		Tool:    domain.ToolClaude,
		Account: domain.Account{Tool: domain.ToolClaude, Name: "trabajo", Home: "/home/u/.claude-trabajo", Command: "claude-trabajo"},
		Manifest: app.Manifest{
			CreatedAt: t0, Tool: domain.ToolClaude, ToolVersion: "2.1.0",
			Source:  app.SourceHost{OS: "darwin", Hostname: "mac" + evil},
			Project: domain.Project{Cwd: "/Users/u/repo", Git: &domain.GitInfo{Remote: "git@x:r.git", Branch: "main", Head: "0123456789abcdef"}},
		},
		Plan: &app.ImportPlan{
			Summary: domain.ImportSummary{
				Sessions: sessions()[:1], Source: domain.Project{Cwd: "/Users/u/repo"},
				DestCwd: "/home/u/repo", DestFromManifest: true,
				RewriteFrom: "/Users/u/repo", RewriteTo: "/home/u/repo", Replace: []string{"aaaa-1111"},
				Items: []domain.ImportItem{
					{Kind: domain.ItemMemory, Skipped: true},
					{Kind: domain.ItemCheckpoints, Dest: "/home/u/.claude-trabajo/file-history"},
					{Kind: domain.ItemIndex, Dest: "/x/index", Merge: true},
				},
			},
			Warnings:      []domain.Warning{{Code: domain.WarnGeneric, Text: "aviso del adaptador " + evil}},
			Confirmations: []domain.Confirmation{{ID: domain.ConfirmReplace, Text: "¿Reemplazar la sesión aaaa-1111 que ya existe (con respaldo)?", Danger: true}},
		},
		LocalVersion: "2.2.0", LocalFound: true,
	}
}

func TestImportPlan(t *testing.T) {
	golden(t, "import_plan", ImportPlan(importPreview()))
	confirmed := importPreview()
	confirmed.DestConfirmed = true // ya se preguntó ConfirmDestCwd: el plan no lo repite
	golden(t, "import_plan_dest_confirmed", ImportPlan(confirmed))
	pv := importPreview()
	pv.LocalFound, pv.DryRun = false, true
	pv.Plan.Summary.DestFromManifest = false
	golden(t, "import_plan_missing_tool", ImportPlan(pv))
}

func TestImportResult(t *testing.T) {
	pv := importPreview()
	ok := &app.ImportResult{Preview: pv,
		Install: &fsplan.Result{Written: []string{"/a"}, MovedToBackup: []string{"/a"}, BackupDir: "/bk/1",
			Stats: fsplan.Stats{Changed: 12, Invalid: 1}, Conflicts: []string{"/m/MEMORY.md"}, Warnings: []string{"enlace omitido"}},
		Resume: []app.ResumeHint{{SessionID: "aaaa-1111", Cwd: "/home/u/repo", Argv: []string{"claude-trabajo", "--resume", "aaaa-1111"}}}}
	golden(t, "import_result", ImportResult(ok, domain.ShellSh, nil))
	partial := &app.ImportResult{Preview: pv, Install: &fsplan.Result{Written: []string{"/a"},
		MovedToBackup: []string{"/a", "/b" + evil}, BackupDir: "/bk/2"}}
	golden(t, "import_result_partial", ImportResult(partial, domain.ShellSh, errors.New("disco lleno "+evil)))
	nothing := &app.ImportResult{Preview: pv, Install: &fsplan.Result{}}
	golden(t, "import_result_nothing", ImportResult(nothing, domain.ShellSh, errors.New("falló")))
	dry := &app.ImportResult{Preview: pv, DryRun: true, Install: &fsplan.Result{Written: []string{"/a", "/b"}, Conflicts: []string{"/c"}}}
	golden(t, "import_result_dry", ImportResult(dry, domain.ShellSh, nil))
}

func TestExportPlanAndResult(t *testing.T) {
	pv := &app.ExportPreview{Tool: domain.ToolClaude, Account: domain.Account{Name: "default", IsDefault: true},
		Output: "repo-20261113-1030.copysse",
		Plan: &app.ExportPlan{Sessions: sessions(), Project: domain.Project{Cwd: "/home/u/repo"}, WithMemory: true,
			Warnings: []domain.Warning{{Code: domain.WarnSessionRunning, Text: "la sesión bbbb-2222 está abierta"}}}}
	golden(t, "export_plan", ExportPlan(pv))
	golden(t, "export_result", ExportResult(&app.ExportResult{Preview: pv,
		Bundle: &app.BundleInfo{Path: "/tmp/mi repo.copysse", Size: 5 << 20}}))
}

func TestAuthRenderers(t *testing.T) {
	rows := []app.AccountAuth{
		{Account: domain.Account{Tool: domain.ToolClaude, Name: "default", Home: "/home/u/.claude", IsDefault: true},
			Status: domain.AuthStatus{Verified: true, LoggedIn: true, Method: "claude.ai"}},
		{Account: domain.Account{Tool: domain.ToolClaude, Name: "trabajo", Home: "/home/u/.claude-trabajo", Command: "claude-trabajo", AuthMode: domain.AuthToken},
			Status: domain.AuthStatus{Verified: true, HasToken: true}},
		{Account: domain.Account{Tool: domain.ToolClaude, Name: "rota", Home: "/r"}, Err: errors.New("sin claude " + evil)},
	}
	golden(t, "auth_status", AuthStatusTable(rows))
	acc := rows[1].Account
	info := app.PayloadInfo{Tool: domain.ToolClaude, Mode: domain.AuthCreds, Account: "trabajo", CreatedAt: t0, SourceHost: evil}
	var lines Lines
	for _, pv := range []*app.AuthPreview{
		{Action: app.AuthExportFile, Account: acc, Payload: app.PayloadInfo{Mode: domain.AuthToken}, Dest: "t.copysse-auth"},
		{Action: app.AuthSend, Account: acc, Payload: app.PayloadInfo{Mode: domain.AuthToken}, Remote: &app.Remote{Host: "pc", Account: "trabajo"}, Command: "ssh pc -- copysse auth receive"},
		{Action: app.AuthImportFile, Account: acc, Payload: info},
	} {
		lines = append(append(lines, Preview(pv)...), sep)
	}
	lines = append(lines, AuthExportResult(&app.AuthExportResult{Preview: &app.AuthPreview{Action: app.AuthExportFile, Account: acc}, Path: "t.copysse-auth"})...)
	lines = append(lines, AuthInstallResult(&app.AuthInstallResult{Preview: &app.AuthPreview{Account: acc},
		Result: &app.AuthImportResult{Mode: domain.AuthToken, Written: []string{"/tok"}, Backup: "/bk/tok"}})...)
	golden(t, "auth_previews", lines)
}

func TestAccountRenderers(t *testing.T) {
	accs := []domain.Account{
		{Tool: domain.ToolClaude, Name: "default", Home: "/home/u/.claude", IsDefault: true},
		{Tool: domain.ToolClaude, Name: "trabajo", Home: "/home/u/.claude-trabajo", Command: "claude-trabajo", AuthMode: domain.AuthLogin},
	}
	golden(t, "accounts", AccountsTable(accs))
	add := &app.AccountPreview{Action: app.AccountAdd, Account: accs[1], From: &accs[0],
		Provision: &app.ProvisionPlan{Items: []string{"settings.json", "hooks"}, Missing: []string{"CLAUDE.md"}}}
	rm := &app.AccountPreview{Action: app.AccountRemove, Account: accs[1], Registered: true, HomeExists: true, HasToken: true, Logout: true,
		Warnings: []domain.Warning{{Text: "hay 1 sesión abierta con esta cuenta; ciérrala antes"}}}
	lines := append(Preview(add), sep)
	lines = append(append(lines, Preview(rm)...), sep)
	lines = append(append(lines, AddAccountResult(&app.AddAccountResult{Preview: add, ShellFiles: []string{"/s.sh", "/s.ps1"}})...), sep)
	lines = append(append(lines, RemoveAccountResult(&app.RemoveAccountResult{Preview: rm, LoggedOut: true, BackupDir: "/bk/x", TokenDeleted: true})...), sep)
	lines = append(lines, UseHint(&app.UseResult{Account: accs[1], Launcher: "claude-trabajo", EnvVar: "CLAUDE_CONFIG_DIR", Home: "/home/u/mi dir", Shell: domain.ShellSh})...)
	lines = append(lines, UseHint(&app.UseResult{Account: accs[1], Launcher: "claude-trabajo", EnvVar: "CLAUDE_CONFIG_DIR", Home: `C:\Users\u\it's`, Shell: domain.ShellPowerShell, ShellReady: true})...)
	golden(t, "accounts_previews", lines)
}

// Ningún renderizador deja pasar caracteres de control ni bidi.
func TestNothingUnsafeReachesOutput(t *testing.T) {
	all := [][]string{
		SessionsTable(&app.SessionList{Sessions: sessions()}).Strings(),
		ImportPlan(importPreview()).Strings(),
		Warnings([]domain.Warning{{Text: evil}}).Strings(),
		{Confirmation(domain.Confirmation{Text: evil, Danger: true}), Error(errors.New(evil))},
		ResumeHints([]app.ResumeHint{{Cwd: evil, Argv: []string{evil, evil}, Env: []string{"K=" + evil}}},
			domain.Account{Name: evil, Command: evil}, domain.ShellSh).Strings(),
		ResumeHints([]app.ResumeHint{{Cwd: evil, Argv: []string{evil}, Env: []string{"K=" + evil}}},
			domain.Account{Name: evil}, domain.ShellPowerShell).Strings(),
		{Check(KindWarn, evil).Text},
	}
	for _, lines := range all {
		for _, l := range lines {
			if strings.ContainsAny(l, "\x1b\u202e\r\n") {
				t.Errorf("salida insegura: %q", l)
			}
		}
	}
}

func TestNilInputs(t *testing.T) {
	if ExportPlan(nil) != nil || ExportResult(nil) != nil || ImportPlan(nil) != nil || AuthPreview(nil) != nil ||
		AccountPreview(nil) != nil || AddAccountResult(nil) != nil || RemoveAccountResult(nil) != nil || UseHint(nil) != nil ||
		AuthExportResult(nil) != nil || AuthInstallResult(nil) != nil || Preview(nil) != nil || ImportResult(nil, domain.ShellSh, nil) != nil {
		t.Error("una entrada nil debe dar nil")
	}
	if got := ImportResult(nil, domain.ShellSh, errors.New("x")); len(got) != 1 {
		t.Errorf("ImportResult(nil, err) = %v", got)
	}
	if Error(nil) != "" || Join(nil) != "" {
		t.Error("Error(nil)/Join(nil)")
	}
}
