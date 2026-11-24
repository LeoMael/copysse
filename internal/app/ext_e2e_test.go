package app_test

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"copysse/internal/app"
	"copysse/internal/app/apptest"
	"copysse/internal/app/apptest/exttest"
	"copysse/internal/domain"
	"copysse/internal/infra/bundle"
	"copysse/internal/infra/filekind"
	"copysse/internal/infra/secret"
)

// ageVault es un SecretVault real (age con frase de paso) sin terminal.
type ageVault struct{ pass string }

func (v ageVault) Seal(_ context.Context, dst string, p domain.SecretPayload) error {
	if err := p.Validate(); err != nil {
		return err
	}
	plain, err := secret.MarshalPayload(p)
	if err != nil {
		return err
	}
	enc, err := secret.Encrypt(plain, v.pass)
	if err != nil {
		return err
	}
	return secret.WriteNew(dst, enc)
}

func (v ageVault) Unseal(_ context.Context, src string) (domain.SecretPayload, error) {
	enc, err := os.ReadFile(src)
	if err != nil {
		return domain.SecretPayload{}, err
	}
	plain, err := secret.Decrypt(enc, v.pass)
	if err != nil {
		return domain.SecretPayload{}, err
	}
	return secret.ParsePayload(plain)
}

type realEnv struct {
	svc  *app.Extensions
	fs   *apptest.Installer
	conf *exttest.Confirmer
	tmp  string
	out  string
	dst  *exttest.Tool
}

// newRealEnv usa el formato .copysse de verdad (bundle.IO) y age de verdad.
func newRealEnv(t *testing.T, pass string) *realEnv {
	t.Helper()
	tmp := t.TempDir()
	skill := exttest.Skill("uno", "contenido uno")
	skill.Files = append(skill.Files, domain.PayloadFile{Path: "scripts/run.sh", Mode: 0o755, Data: []byte("echo hi")})
	src := claudeTool(map[string][]domain.ExtPayload{"default": {skill, exttest.MCP("db", "run-db", dbSecret)}})
	dst := exttest.New(domain.ToolCodex)
	b := bundle.IO{Version: "test", TempDir: tmp}
	fs := &apptest.Installer{}
	scratch := func() (string, func() error, error) {
		d, err := os.MkdirTemp(tmp, "scratch-")
		return d, func() error { return os.RemoveAll(d) }, err
	}
	svc, err := app.NewExtensions(app.ExtensionsDeps{Tools: apptest.Source[app.Tool]{src, dst}, Accounts: twoAccounts, Bundles: b,
		Output: b, FS: fs, Vault: ageVault{pass: pass}, Scratch: scratch, Clock: apptest.Clock})
	if err != nil {
		t.Fatal(err)
	}
	return &realEnv{svc: svc, fs: fs, conf: &exttest.Confirmer{}, tmp: tmp, out: filepath.Join(t.TempDir(), "ext.copysse"), dst: dst}
}

func (e *realEnv) export(t *testing.T, with bool) {
	t.Helper()
	req := app.ExtExportRequest{From: app.Target{Tool: domain.ToolClaude}, WithSecrets: with, Output: e.out,
		Select: app.ExtSelection{Kinds: []domain.ExtKind{domain.ExtSkill, domain.ExtMCP}}}
	if _, err := e.svc.Export(ctx, req, e.conf); err != nil {
		t.Fatal(err)
	}
}

func (e *realEnv) importReq(with bool) app.ExtImportRequest {
	return app.ExtImportRequest{Path: e.out, To: app.Target{Tool: domain.ToolCodex}, Install: app.ExtInstallRequest{WithSecrets: with}}
}

func TestRealBundleRoundTripEncryptsSecrets(t *testing.T) {
	e := newRealEnv(t, "una frase larga")
	e.export(t, true)
	raw, err := os.ReadFile(e.out)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(raw), dbSecret.Value) {
		t.Error("el valor secreto está en claro en el archivo (gzip no lo oculta, pero no debería ni estar sin cifrar en el índice)")
	}
	if fi, _ := os.Stat(e.out); fi.Mode().Perm() != 0o600 {
		t.Errorf("permisos del paquete = %v", fi.Mode().Perm())
	}
	if _, err := e.svc.Import(ctx, e.importReq(true), e.conf); err != nil {
		t.Fatal(err)
	}
	got := e.dst.Planned[len(e.dst.Planned)-1].Payloads
	if len(got) != 2 || got[1].Secrets[0] != dbSecret {
		t.Fatalf("cargas importadas = %+v", got)
	}
	if got[0].Files[1].Mode != 0o755 || got[0].Ext.Hash == "" {
		t.Errorf("modo o hash perdidos: %+v", got[0])
	}
	if left, _ := os.ReadDir(e.tmp); len(left) != 0 {
		t.Errorf("quedaron carpetas temporales: %v", left)
	}
}

func TestRealBundleWrongPassphraseInstallsNothing(t *testing.T) {
	e := newRealEnv(t, "una frase larga")
	e.export(t, true)
	e2 := newRealEnv(t, "otra frase larga")
	e2.out = e.out
	if _, err := e2.svc.Import(ctx, e2.importReq(true), e2.conf); err == nil {
		t.Error("descifró con otra frase de paso")
	}
	if len(e2.fs.Plans) != 0 {
		t.Error("instaló algo con la frase incorrecta")
	}
	// Sin pedir los secretos no hace falta la frase de paso.
	if _, err := e2.svc.Import(ctx, e2.importReq(false), e2.conf); err != nil {
		t.Errorf("importar sin secretos: %v", err)
	}
}

func TestRealBundleKindIsRecognized(t *testing.T) {
	e := newRealEnv(t, "una frase larga")
	e.export(t, false)
	// Inspect lo reconoce y no falla.
	b := bundle.IO{Version: "test", TempDir: e.tmp}
	sessions, err := app.NewSessions(app.SessionsDeps{Tools: apptest.Source[app.Tool]{claudeTool(nil)}, Accounts: twoAccounts, Bundles: b,
		Output: b, Host: b, FS: e.fs})
	if err != nil {
		t.Fatal(err)
	}
	in, err := sessions.Inspect(ctx, e.out)
	if err != nil || in.Kind != app.BundleKindExtensions || !in.Manifest.IsExtensions() || !in.Known {
		t.Fatalf("Inspect = %+v %v", in, err)
	}
	// El detector de archivos lo distingue de uno de conversaciones.
	det, err := app.NewFileDetector(apptest.Source[app.Tool]{claudeTool(nil)}, filekind.Probe{})
	if err != nil {
		t.Fatal(err)
	}
	d, err := det.DetectFile(ctx, e.out)
	if err != nil || d.Kind != app.FileExtensions || d.Manifest == nil || !d.Known {
		t.Errorf("DetectFile = %+v %v", d, err)
	}
	// Importar sesiones con él es un error claro, y no instala nada.
	_, err = sessions.ImportSessions(ctx, e.out, app.Target{}, app.ImportRequest{}, e.conf)
	if err == nil || !strings.Contains(err.Error(), "ext import") || len(e.fs.Plans) != 0 {
		t.Errorf("ImportSessions con extensiones: %v", err)
	}
}
