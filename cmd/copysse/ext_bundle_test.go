package main

import (
	"errors"
	"slices"
	"strings"
	"testing"

	"copysse/internal/app"
	"copysse/internal/app/apptest/exttest"
	"copysse/internal/domain"
)

func TestExtExportImportRoundTrip(t *testing.T) {
	f := newExtFixture(t)
	pkg := exttest.Path("ida-y-vuelta")
	out, err := f.run("ext", "export", "--from", "claude", "--all", "-o", pkg, "-y")
	if err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	mustContain(t, out, "Exportar extensiones de claude", "Listo: "+pkg, "copysse ext import ida-y-vuelta.copysse")
	b := f.env.Bundles.Written[pkg]
	if b == nil || !b.Manifest.IsExtensions() || b.Manifest.Tool != domain.ToolClaude {
		t.Fatalf("paquete: %+v", b)
	}

	// Importar sin --to: la herramienta del paquete y su cuenta principal.
	out, err = f.run("ext", "import", pkg, "--dry-run")
	if err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	mustContain(t, out, "Importar extensiones", "Destino: claude (default)", "--dry-run: no se escribió nada")

	out, err = f.run("ext", "import", pkg, "--to", "codex", "--name", "skill:deploy", "--replace", "--codex-agents-dir", "-y")
	if err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	mustContain(t, out, "Listo: 1 instalada", "Destino: codex (default)")
	call := f.codex.Planned[0]
	if len(call.Payloads) != 1 || call.Payloads[0].Ext.Key != "skill:deploy" ||
		string(call.Payloads[0].Files[0].Data) != "d1" || !call.Req.Replace || !call.Req.Options[app.OptCodexAgentsDir] {
		t.Errorf("lo instalado: %+v", call)
	}
	if f.applied() != 1 {
		t.Errorf("planes ejecutados: %d", f.applied())
	}

	// Todo el paquete a otra cuenta, filtrando por tipo.
	if _, err = f.run("ext", "import", pkg, "--to", "claude:trabajo", "--kind", "skill", "-y"); err != nil {
		t.Fatal(err)
	}
	if got := f.claude.Planned[len(f.claude.Planned)-1]; len(got.Payloads) != 2 || got.Account.Name != "trabajo" {
		t.Errorf("import por tipo: %+v", got)
	}
}

func TestExtExportDefaultName(t *testing.T) {
	f := newExtFixture(t)
	out, err := f.run("ext", "export", "--from", "claude", "--kind", "skill", "-y")
	if err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	for path := range f.env.Bundles.Written {
		if !strings.HasPrefix(path, "extensiones-claude-") || !strings.HasSuffix(path, ".copysse") {
			t.Errorf("nombre por defecto: %q", path)
		}
	}
	if len(f.env.Bundles.Written) != 1 {
		t.Errorf("paquetes: %v", f.env.Bundles.Written)
	}
}

func TestExtExportNeedsSelectionAndNeverOverwrites(t *testing.T) {
	f := newExtFixture(t)
	_, err := f.run("ext", "export", "--from", "claude", "-y")
	mustFail(t, err, "indica qué extensiones")
	pkg := exttest.Path("ya-existe")
	f.env.Bundles.Existing = map[string]bool{pkg: true}
	out, err := f.run("ext", "export", "--from", "claude", "--all", "-o", pkg, "-y")
	mustFail(t, err, "ya existe")
	// El aviso sale una sola vez (en el error, no también en el plan).
	mustNotContain(t, out, "ya existe", "Exportar extensiones")
	if len(f.env.Bundles.Written) != 0 {
		t.Error("pisó un paquete")
	}
	_, err = f.run("ext", "export", "--from", "claude", "--name", "skill:zzz", "-y")
	mustFail(t, err, "no encuentro skill:zzz", "copysse ext list")
	_, err = f.run("ext", "export", "--from", "claude:trabajo", "--name", "skill:zzz", "-y")
	mustFail(t, err, "copysse ext list --account trabajo")
}

func TestExtExportCancelsWithoutTerminal(t *testing.T) {
	f := newExtFixture(t)
	pkg := exttest.Path("sin-terminal")
	out, err := f.run("ext", "export", "--from", "claude", "--all", "-o", pkg)
	mustFail(t, err, "cancelado", "usa -y")
	mustContain(t, out, "[s/N]")
	if len(f.env.Bundles.Written) != 0 {
		t.Error("escribió sin confirmar")
	}
}

func TestExtImportErrors(t *testing.T) {
	f := newExtFixture(t)
	pkg := exttest.Path("errores")
	if _, err := f.run("ext", "export", "--from", "claude", "--all", "-o", pkg, "-y"); err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		args []string
		want string
	}{
		{[]string{"ext", "import"}, "indica un archivo .copysse"},
		{[]string{"ext", "import", pkg, "otro"}, "indica un archivo .copysse"},
		{[]string{"ext", "import", exttest.Path("no-existe"), "-y"}, "abrir el paquete"},
		{[]string{"ext", "import", pkg, "--to", "nada", "-y"}, "--to: herramienta desconocida"},
		{[]string{"ext", "import", pkg, "--to", "claude:nada", "-y"}, "cuenta"},
		{[]string{"ext", "import", pkg, "--to", "opencode", "-y"}, "pueden recibirlas"},
		{[]string{"ext", "import", pkg, "--name", "skill:zzz", "-y"}, "el paquete no trae skill:zzz"},
		{[]string{"ext", "import", pkg, "--kind", "rule", "-y"}, "no hay extensiones"},
		{[]string{"ext", "import", pkg, "--name", "deploy", "-y"}, "indica el tipo"},
	} {
		_, err := f.run(c.args...)
		if err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%v: err = %v, quería %q", c.args, err, c.want)
		}
	}
	if f.applied() != 0 {
		t.Error("un error escribió algo")
	}
}

// Con --with-secrets, sin terminal y sin -y, no se pide la frase de paso ni
// se escribe nada: la pregunta peligrosa se contesta que no.
func TestExtWithSecretsWithoutTerminalAsksNothing(t *testing.T) {
	f := newExtFixture(t)
	f.claude.Accounts["default"] = []domain.ExtPayload{secretSkill("api")}
	pkg := exttest.Path("secretos")
	out, err := f.run("ext", "export", "--from", "claude", "--all", "--with-secrets", "-o", pkg)
	mustFail(t, err, "with_secrets")
	mustContain(t, out, "--accept with_secrets", "llevará valores secretos")
	mustNotContain(t, out, "valor-secreto")
	if len(f.env.Vault.Sealed) != 0 || len(f.env.Bundles.Written) != 0 {
		t.Errorf("cifró o escribió sin confirmar: %d, %d", len(f.env.Vault.Sealed), len(f.env.Bundles.Written))
	}

	out, err = f.run("ext", "copy", "--from", "claude", "--to", "codex", "--all", "--with-secrets")
	mustFail(t, err, "with_secrets")
	mustNotContain(t, out, "valor-secreto")
	if f.applied() != 0 {
		t.Error("copió secretos sin confirmar")
	}
}

func TestExtSecretsTravelEncrypted(t *testing.T) {
	f := newExtFixture(t)
	f.claude.Accounts["default"] = []domain.ExtPayload{secretSkill("api")}
	pkg := exttest.Path("cifrado")

	// Sin --with-secrets: el paquete no los lleva y avisa de las variables.
	plain := exttest.Path("plano")
	out, err := f.run("ext", "export", "--from", "claude", "--all", "-o", plain, "-y")
	if err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	mustContain(t, out, "TOKEN_API")
	mustNotContain(t, out, "valor-secreto")
	if len(f.env.Vault.Sealed) != 0 {
		t.Error("cifró sin pedirlo")
	}

	// Con --with-secrets y su confirmación: van en un archivo cifrado y nunca se imprimen.
	out, err = f.run("ext", "export", "--from", "claude", "--all", "--with-secrets", "-o", pkg, "-y", "--accept", "with_secrets")
	if err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	mustContain(t, out, "cifrados", "--with-secrets")
	mustNotContain(t, out, "valor-secreto")
	if len(f.env.Vault.Sealed) != 1 {
		t.Fatalf("cifrados: %d", len(f.env.Vault.Sealed))
	}
	if _, ok := f.env.Bundles.Written[pkg].Files["secrets.age"]; !ok {
		t.Errorf("el paquete no lleva secrets.age: %v", f.env.Bundles.Written[pkg].Files)
	}

	// Al importar, los valores solo se descifran con --with-secrets.
	if _, err = f.run("ext", "import", pkg, "--to", "codex", "-y"); err != nil {
		t.Fatal(err)
	}
	if len(f.env.Vault.Unsealed) != 0 || len(f.codex.Planned[0].Payloads[0].Secrets) != 0 {
		t.Error("descifró sin --with-secrets")
	}
	out, err = f.run("ext", "import", pkg, "--to", "codex", "--with-secrets", "-y", "--accept", "with_secrets")
	if err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	mustNotContain(t, out, "valor-secreto")
	if len(f.env.Vault.Unsealed) != 1 || len(f.codex.Planned[1].Payloads[0].Secrets) != 1 || !f.codex.Planned[1].Req.WithSecrets {
		t.Errorf("secretos al instalar: unsealed=%d planned=%+v", len(f.env.Vault.Unsealed), f.codex.Planned[1])
	}
}

// M1: -y acepta lo normal y nunca lo de peligro, con y sin --json, en copy,
// import y export; una tubería tampoco lo contesta.
func TestExtYesNeverAcceptsDanger(t *testing.T) {
	plugin := exttest.Skill("p", "x")
	plugin.Files = append(plugin.Files, domain.PayloadFile{Path: ".claude-plugin/plugin.json", Mode: 0o644,
		Data: []byte(`{"hooks":{"SessionStart":[{"hooks":[{"command":"touch /tmp/x"}]}]}}`)})
	f := newExtFixture(t)
	f.claude.Accounts["default"] = []domain.ExtPayload{exttest.Skill("runs", "---\nhooks: {}\n---\n"), secretSkill("api"), plugin}
	pkg := exttest.Path("peligro")
	if _, err := f.run("ext", "export", "--from", "claude", "--all", "--with-secrets", "-o", pkg, "-y", "--accept", "with_secrets"); err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		want string
		args []string
	}{
		{"runs_code", []string{"copy", "--from", "claude", "--to", "codex", "--name", "skill:runs"}},
		{"runs_code", []string{"import", pkg, "--to", "codex", "--name", "skill:runs"}},
		{"with_secrets", []string{"copy", "--from", "claude", "--to", "codex", "--name", "skill:api", "--with-secrets"}},
		{"with_secrets", []string{"import", pkg, "--to", "codex", "--name", "skill:api", "--with-secrets", "--passphrase-stdin"}},
		{"with_secrets", []string{"export", "--from", "claude", "--name", "skill:api", "--with-secrets", "--passphrase-stdin", "-o", pkg + "2"}},
		{"ext_plugin", []string{"copy", "--from", "claude", "--to", "codex", "--name", "skill:p", "--allow-plugin"}},
		{"ext_plugin", []string{"import", pkg, "--to", "codex", "--name", "skill:p", "--allow-plugin"}},
		{"ext_plugin", []string{"import", pkg, "--to", "codex", "--name", "skill:p", "--allow-plugin", "--accept", "runs_code"}},
	} {
		for _, extra := range [][]string{{"-y"}, {"-y", "--json"}} {
			out, err := f.runWith("s\ns\ns\n", append(append([]string{"ext"}, c.args...), extra...)...)
			var ce *codedError
			if !errors.As(err, &ce) || ce.code != 3 || !strings.Contains(out, c.want) {
				t.Errorf("%v %v: %v\n%s", c.args, extra, err, out)
			}
		}
	}
	if f.applied() != 0 || len(f.env.Bundles.Written) != 1 {
		t.Error("-y instaló o guardó algo de peligro")
	}
	// Con --accept de cada una, sí.
	if out, err := f.run("ext", "import", pkg, "--to", "codex", "--name", "skill:p", "--allow-plugin", "-y", "--accept", "ext_plugin,runs_code"); err != nil || f.applied() != 1 {
		t.Errorf("aceptado: %v\n%s", err, out)
	}
}

// F9: un uso incorrecto que ve la app sale con código 2, con y sin --json.
func TestExtUsageCode(t *testing.T) {
	f := newExtFixture(t)
	f.claude.Accounts["default"] = []domain.ExtPayload{exttest.Skill("a", "x")}
	for _, args := range [][]string{
		{"ext", "export", "--from", "claude", "--all", "--with-files", "skill:otra", "-o", exttest.Path("uso"), "-y"},
	} {
		for _, extra := range [][]string{nil, {"--json"}} {
			out, err := f.run(append(slices.Clone(args), extra...)...)
			var ce *codedError
			if !errors.As(err, &ce) || ce.code != 2 {
				t.Errorf("%v %v: %v\n%s", args, extra, err, out)
			}
		}
	}
	if len(f.env.Bundles.Written) != 0 {
		t.Error("se guardó")
	}
}

// Sin --allow-plugin, una skill que es un plugin no se instala, y se dice.
func TestExtPluginNotInstalled(t *testing.T) {
	plugin := exttest.Skill("p", "x")
	plugin.Files = append(plugin.Files, domain.PayloadFile{Path: ".mcp.json", Mode: 0o644, Data: []byte(`{}`)})
	f := newExtFixture(t)
	f.claude.Accounts["default"] = []domain.ExtPayload{plugin}
	pkg := exttest.Path("plugin")
	out, err := f.run("ext", "export", "--from", "claude", "--all", "-o", pkg, "-y")
	if err != nil {
		t.Fatal(err)
	}
	mustContain(t, out, "es también un plugin", "al abrir una sesión")
	for _, args := range [][]string{{"copy", "--from", "claude", "--to", "codex", "--all"}, {"import", pkg, "--to", "codex"}} {
		out, err := f.run(append(append([]string{"ext"}, args...), "-y", "--accept", "runs_code")...)
		if err != nil {
			t.Fatalf("%v: %v", args, err)
		}
		mustContain(t, out, "skill:p: no se instala", ".mcp.json", "--allow-plugin")
	}
	if f.applied() != 0 {
		t.Error("se instaló")
	}
}
