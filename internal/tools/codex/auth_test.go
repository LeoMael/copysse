package codex

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"copysse/internal/app"
	"copysse/internal/domain"
	"copysse/internal/infra/secretwrite"
)

const (
	authChatGPT = `{"OPENAI_API_KEY":null,"tokens":{"id_token":"a.b.c","access_token":"at-falso","refresh_token":"rt-falso","account_id":"acc"},"last_refresh":"2026-11-13T00:00:00Z"}`
	authAPIKey  = `{"OPENAI_API_KEY":"sk-falsa"}`
)

func TestStoreMode(t *testing.T) {
	home := t.TempDir()
	if m, ex, err := StoreMode(home); m != StoreFile || ex || err != nil {
		t.Errorf("sin config.toml: %q %v %v", m, ex, err)
	}
	cases := map[string]string{
		"model = \"o3\"\n":                                              StoreFile,
		"cli_auth_credentials_store = \"keyring\"\n":                    StoreKeyring,
		"  cli_auth_credentials_store='auto' # comentario\n":            StoreAuto,
		"\"cli_auth_credentials_store\" = \"ephemeral\"\n":              StoreEphemeral,
		"[perfil]\ncli_auth_credentials_store = \"keyring\"\n":          StoreFile, // es de una tabla
		"# cli_auth_credentials_store = \"keyring\"\nmodel = \"a#b\"\n": StoreFile,
	}
	for cfg, want := range cases {
		write(t, filepath.Join(home, ConfigFile), cfg)
		if m, _, err := StoreMode(home); m != want || err != nil {
			t.Errorf("%q: %q %v; quiero %q", cfg, m, err, want)
		}
	}
	write(t, filepath.Join(home, ConfigFile), "cli_auth_credentials_store = \"raro\"\n")
	if _, _, err := StoreMode(home); err == nil {
		t.Error("un modo desconocido debería fallar")
	}
}

func TestAuthKind(t *testing.T) {
	if k, err := AuthKind([]byte(authChatGPT)); k != AuthKindChatGPT || err != nil {
		t.Errorf("chatgpt: %q %v", k, err)
	}
	if k, err := AuthKind([]byte(authAPIKey)); k != AuthKindAPIKey || err != nil {
		t.Errorf("apikey: %q %v", k, err)
	}
	for _, bad := range []string{`[]`, `{}`, `{"tokens":{"access_token":"x"}}`, `{"OPENAI_API_KEY":""}`, `no json`, `null`} {
		if _, err := AuthKind([]byte(bad)); err == nil {
			t.Errorf("%q debería fallar", bad)
		} else if strings.Contains(err.Error(), "falso") {
			t.Errorf("el error no debe mostrar valores: %v", err)
		}
	}
}

func TestAuthExport(t *testing.T) {
	base := env(t)
	src := filepath.Join(base, "codexA")
	write(t, authPath(src), authChatGPT)
	tool, acc, ctx := &Tool{}, account("trabajo", src), context.Background()
	p, warns, err := tool.Export(ctx, acc, domain.AuthCreds)
	if err != nil || !hasWarning(warns, domain.WarnCredsShared) || p.Data != authChatGPT || p.Mode != domain.AuthCreds || p.Tool != domain.ToolCodex || p.Account != "trabajo" {
		t.Fatalf("Export: %v %v", p, err)
	}
	if _, _, err := tool.Export(ctx, acc, domain.AuthToken); !errors.Is(err, app.ErrUnsupported) {
		t.Errorf("modo token: %v", err)
	}
	write(t, filepath.Join(src, ConfigFile), "cli_auth_credentials_store = \"keyring\"\n")
	if _, _, err := tool.Export(ctx, acc, domain.AuthCreds); !errors.Is(err, ErrKeyring) {
		t.Errorf("keyring: %v", err)
	}
	write(t, filepath.Join(src, ConfigFile), "cli_auth_credentials_store = \"auto\"\n")
	if _, w, err := tool.Export(ctx, acc, domain.AuthCreds); err != nil || !hasWarning(w, domain.WarnGeneric) {
		t.Errorf("auto con archivo: %v %v", w, err)
	}
	_ = os.Remove(authPath(src))
	if _, _, err := tool.Export(ctx, acc, domain.AuthCreds); !errors.Is(err, ErrKeyring) {
		t.Errorf("auto sin archivo: %v", err)
	}
	write(t, filepath.Join(src, ConfigFile), "cli_auth_credentials_store = \"ephemeral\"\n")
	if _, _, err := tool.Export(ctx, acc, domain.AuthCreds); err == nil {
		t.Error("ephemeral debería fallar")
	}
	_ = os.Remove(filepath.Join(src, ConfigFile))
	if _, _, err := tool.Export(ctx, acc, domain.AuthCreds); err == nil {
		t.Error("sin auth.json debería fallar")
	}
}

func TestAuthImport(t *testing.T) {
	base := env(t)
	dst := filepath.Join(base, "codexB")
	bkRoot, hooked := t.TempDir(), 0
	w := secretwrite.Writer{Backup: func() (string, error) { return os.MkdirTemp(bkRoot, "bk-") },
		Hook: func(f *os.File) (*os.File, error) { hooked++; return f, nil }}
	tool, acc, ctx := New(w), account("trabajo", dst), context.Background()
	payload := func(data string) domain.SecretPayload {
		return domain.SecretPayload{Format: domain.SecretFormat, Tool: domain.ToolCodex, Mode: domain.AuthCreds, Data: data}
	}
	if _, err := tool.Import(ctx, acc, payload(authChatGPT)); !errors.Is(err, ErrNoHome) {
		t.Errorf("un CODEX_HOME inexistente debería fallar: %v", err)
	}
	mkdir(t, dst)
	if _, err := tool.Import(ctx, acc, payload(`{}`)); err == nil {
		t.Error("un auth.json sin credenciales debería fallar")
	}
	res, err := tool.Import(ctx, acc, payload(authChatGPT))
	if err != nil || res.Backup != "" || len(res.Written) != 1 || read(t, res.Written[0]) != authChatGPT {
		t.Fatalf("Import: %+v %v", res, err)
	}
	if !hasWarning(res.Warnings, domain.WarnCredsShared) || !strings.Contains(res.Warnings[len(res.Warnings)-1].Text, "la vuelves a copiar") {
		t.Errorf("falta el aviso de sesión compartida: %v", res.Warnings)
	}
	checkPerm(t, res.Written[0])
	res, err = tool.Import(ctx, acc, payload(authAPIKey))
	if err != nil || res.Backup == "" || read(t, res.Backup) != authChatGPT || read(t, res.Written[0]) != authAPIKey {
		t.Fatalf("Import con respaldo: %+v %v", res, err)
	}
	checkPerm(t, res.Backup)
	// El escritor inyectado hace el respaldo (en su carpeta) y aplica el
	// hook a auth.json y al respaldo: 2 escrituras + 1 respaldo.
	if !strings.HasPrefix(res.Backup, bkRoot) || hooked != 3 {
		t.Errorf("respaldo %s fuera de %s o hook llamado %d veces", res.Backup, bkRoot, hooked)
	}
	write(t, filepath.Join(dst, ConfigFile), "cli_auth_credentials_store = \"keyring\"\n")
	if _, err := tool.Import(ctx, acc, payload(authChatGPT)); err == nil {
		t.Error("importar en modo keyring debería fallar")
	}
	p := payload("tok")
	p.Mode = domain.AuthToken
	if _, err := tool.Import(ctx, acc, p); !errors.Is(err, app.ErrUnsupported) {
		t.Errorf("modo token: %v", err)
	}
}

func checkPerm(t *testing.T, p string) {
	t.Helper()
	if fi, err := os.Stat(p); err != nil || (runtime.GOOS != "windows" && fi.Mode().Perm() != 0o600) {
		t.Errorf("permisos de %s: %v %v", p, fi, err)
	}
}

func TestStatus(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("script de shell")
	}
	env(t)
	tool, home, ctx := &Tool{Bin: fakeCodex(t)}, t.TempDir(), context.Background()
	acc := account("trabajo", home)
	st, err := tool.Status(ctx, acc)
	if err != nil || !st.Verified || st.LoggedIn || st.Detail != "Not logged in" {
		t.Errorf("sin sesión: %+v %v", st, err)
	}
	write(t, authPath(home), authChatGPT)
	st, err = tool.Status(ctx, acc)
	if err != nil || !st.Verified || !st.LoggedIn || st.Method != "ChatGPT" || st.Detail != "Logged in using ChatGPT" {
		t.Errorf("con sesión: %+v %v", st, err)
	}
	write(t, filepath.Join(home, ConfigFile), "x")
	if st, err := tool.Status(ctx, acc); err == nil || st.Verified || !strings.Contains(err.Error(), "Error loading configuration") {
		t.Errorf("config inválida: %+v %v", st, err)
	}
	tool.Bin = filepath.Join(home, "no-existe")
	if _, err := tool.Status(ctx, acc); !errors.Is(err, ErrNoCodex) {
		t.Errorf("sin codex: %v", err)
	}
	if m := loginMethod("Logged in using an API key - sk-***"); m != "api key" {
		t.Errorf("loginMethod = %q", m)
	}
}

func TestGuides(t *testing.T) {
	tool := &Tool{}
	g := tool.LoginGuide(domain.Account{Tool: domain.ToolCodex, Name: "x", Home: "/h/.codex-x"})
	if !strings.Contains(g, "CODEX_HOME=/h/.codex-x codex login --device-auth") {
		t.Errorf("guía sin función de shell: %s", g)
	}
	g = tool.LoginGuide(domain.Account{Tool: domain.ToolCodex, Name: "x", Home: "/h/.codex-x", Command: "codex-x"})
	if !strings.Contains(g, "\n       codex-x login --device-auth\n") {
		t.Errorf("guía con función de shell: %s", g)
	}
	if l := LogoutHint("codex-x", ""); l != "codex-x logout" {
		t.Errorf("LogoutHint = %q", l)
	}
	if !strings.Contains(SharedWarning, "comparten la sesión") || !strings.Contains(SharedWarning, "Gestión → Cuentas") {
		t.Error("SharedWarning debe decir que la sesión se comparte y dónde se ve si se cierra")
	}
}
