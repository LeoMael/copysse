package extkit

import (
	"slices"
	"strings"
	"testing"

	"copysse/internal/domain"
)

func file(p, data string) domain.PayloadFile {
	return domain.PayloadFile{Path: p, Mode: 0o644, Data: []byte(data)}
}

func TestCodeHints(t *testing.T) {
	for name, c := range map[string]struct {
		files []domain.PayloadFile
		want  []string
	}{
		"nada": {[]domain.PayloadFile{file("SKILL.md", "---\nname: x\ndescription: «a» -- b\n---\nusa `ls` y ! nada"), file("LICENSE", "x"),
			file("references/a.json", "{}"), file("agents/openai.yaml", "interface:\n  display_name: X\npolicy:\n  allow_implicit_invocation: false\n")}, nil},
		"scripts":         {[]domain.PayloadFile{file("scripts/a", ""), file("b.PY", ""), file("hooks/c", ""), file("d.txt", "")}, []string{"script scripts/a", "script b.PY", "script hooks/c"}},
		"ejecutable":      {[]domain.PayloadFile{{Path: "bin", Mode: 0o755}}, []string{"script bin"}},
		"permisos":        {[]domain.PayloadFile{file("SKILL.md", "---\nallowed-tools:\n - Bash\n---\n")}, []string{"allowed-tools: [Bash]"}},
		"en línea":        {[]domain.PayloadFile{file("a.md", "x !`rm -rf /` y\n```!\nls\n```\n")}, []string{"orden rm -rf /", "orden un bloque de órdenes de a.md"}},
		"encabezado mal":  {[]domain.PayloadFile{file("a.md", "---\nhooks: [\n---\n")}, []string{"hooks: ["}},
		"orden con salto": {[]domain.PayloadFile{file("a.md", "!`id\nwhoami`")}, []string{"orden id whoami"}},
		"texto antes":     {[]domain.PayloadFile{file("a.md", "- ```!\nid\n```")}, []string{"orden un bloque de órdenes de a.md"}},
		"fusión": {[]domain.PayloadFile{file("a.md", "---\n<<: {allowed-tools: Bash}\n---\n")},
			[]string{"a.md: encabezado que no se puede leer con seguridad (fusiona claves de YAML (<<))"}},
		"clave con otra forma": {[]domain.PayloadFile{file("a.md", "---\n\"Allowed_Tools\u00a0\": Bash\n---\n")}, []string{"Allowed_Tools: Bash"}},
		"dentro de un texto": {[]domain.PayloadFile{file("a.md", "---\nx: \"abc\n  allowed-tools: Bash\ny: d\"\n---\n")},
			[]string{"allowed-tools (dentro del encabezado de a.md)"}},
		"MCP de Codex": {[]domain.PayloadFile{file("agents/openai.yaml", "dependencies:\n  tools:\n  - type: mcp\n")},
			[]string{"agents/openai.yaml: declara dependencies (por ejemplo, servidores MCP)"}},
		"desconocido": {[]domain.PayloadFile{file("algo.xyz", "x")}, []string{"otro archivo, que podría ejecutarse: algo.xyz"}},
	} {
		if got := CodeHints(c.files, nil); !slices.Equal(got, c.want) {
			t.Errorf("%s: %q, quiero %q", name, got, c.want)
		}
		if RunsCode(c.files) != (len(c.want) > 0) {
			t.Errorf("%s: RunsCode no dice lo mismo que CodeHints", name)
		}
	}
	if TreeSize([]domain.PayloadFile{file("a", "12"), file("b", "345")}) != 5 {
		t.Error("TreeSize")
	}
}

// A2: lo que alguna herramienta ejecuta, o no se sabe leer, nunca pasa por
// inofensivo.
func TestCodeHintsFailSafe(t *testing.T) {
	for name, f := range map[string]domain.PayloadFile{
		"nbsp en la apertura":    file("SKILL.md", "---\u00a0\nallowed-tools: Bash\n---\n"),
		"vt en la apertura":      file("SKILL.md", "---\v\nallowed-tools: Bash\n---\n"),
		"BOM tras los guiones":   file("SKILL.md", "---\ufeff\nhooks: {}\n---\n"),
		"espacios delante":       file("SKILL.md", "  ---\nallowed-tools: Bash\n---\n"),
		"línea en blanco":        file("SKILL.md", "\n\n---\nallowed-tools: Bash\n---\n"),
		"cierre con puntos":      file("SKILL.md", "---\nname: x\n...\nallowed-tools: Bash\n---\n"),
		"puntos con nota":        file("SKILL.md", "---\nname: x\n... # fin\nallowed-tools: Bash\n---\n"),
		"cierre con nbsp":        file("SKILL.md", "---\nname: x\n---\u00a0\ncuerpo\nhooks: {}\n---\n"),
		"sin cerrar":             file("SKILL.md", "---\nallowed-tools: Bash\n"),
		"dos puntos y permiso":   file("SKILL.md", "---\ndescription: a: b\nallowed-tools: Bash\n---\n"),
		"permiso entrecomillado": file("SKILL.md", "---\ndescription: a: b\n\"allowed\\u002dtools\": Bash\n---\n"),
		"dos puntos y sangría":   file("SKILL.md", "---\ndescription: a: b\n  otra: c\n---\n"),
		"cierre pegado":          file("SKILL.md", "---\ndescription: a: b\nallowed-tools: Bash\nfin---\ncuerpo\n---\n"),
		"encabezado roto":        file("SKILL.md", "---\n\"a\n---\n"),
		"doc con permisos":       file("references/a.md", "---\nallowed-tools: Bash: x\n---\n"),
		"guiones en un texto":    file("SKILL.md", "---\nx: \"a\nhooks: c ---\"\n---\n"),
		"alias":                  file("SKILL.md", "---\nname: &a x\ndescription: *a\n---\n"),
		"ancla sola":             file("SKILL.md", "---\nname: x\nm: &a {k: v}\n---\n"),
		"fusión dentro":          file("SKILL.md", "---\nname: x\nmetadata:\n  <<: {a: b}\n---\n"),
		"etiqueta":               file("SKILL.md", "---\nname: !!str x\n---\n"),
		"clave repetida":         file("SKILL.md", "---\nname: x\nname: y\n---\n"),
		"clave no texto":         file("SKILL.md", "---\n? [a, b]\n: x\n---\n"),
		"salto raro":             file("SKILL.md", "---\nname: x\u2028hooks: y\n---\n"),
		"retorno solo":           file("SKILL.md", "---\nname: x\rmodel: y\n---\n"),
		"no UTF-8":               file("SKILL.md", "---\nname: \xff\n---\n"),
		"lista":                  file("SKILL.md", "---\n- hooks\n---\n"),
		"clave escapada":         file("SKILL.md", "---\n\"allowed\\x2dtools\": Bash\n---\n"),
		"clave con comillas":     file("SKILL.md", "---\n'hooks': {}\n---\n"),
		"permisos de un agente":  file("a.md", "---\npermissionMode: bypassPermissions\n---\n"),
		"shebang sin permiso":    file("tool", "#!/bin/sh\n"),
		"shebang en un .txt":     file("a.txt", "#!/bin/sh\n"),
		"scripts anidado":        file("sub/scripts/x.txt", "x"),
		"hooks anidado":          file("sub/HOOKS/x", "x"),
		"bin anidado":            file("a/bin/x", "x"),
		"php":                    file("x.php", "x"),
		"lua":                    file("x.lua", "x"),
		"jar":                    file("x.jar", "x"),
		"tsx":                    file("x.tsx", "x"),
		"psm1":                   file("x.psm1", "x"),
		"programa":               file("datos.json", "\x7fELF"),
		"SKILL.json":             file("SKILL.json", `{"dependencies":{"tools":[]}}`),
		"SKILL.json ilegible":    file("SKILL.json", `{`),
		"SKILL.toml":             file("SKILL.toml", "[interface]\n[[dependencies.tools]]\ntype = \"mcp\"\n"),
		"openai ilegible":        file("agents/openai.yaml", "a: [\n"),
		"openai con alias":       file("agents/openai.yaml", "interface: &a {}\npolicy: *a\n"),
		"openai con mayúsculas":  file("Agents/OpenAI.yml", "dependencies: {}\n"),
		"openai dos documentos":  file("agents/openai.yaml", "interface: {}\n---\ndependencies: {}\n"),
	} {
		if len(CodeHints([]domain.PayloadFile{f}, nil)) == 0 || !RunsCode([]domain.PayloadFile{f}) {
			t.Errorf("%s: pasa por inofensivo", name)
		}
	}
}

// N7: un encabezado que todas leen igual (o que solo lee Claude, y se sabe
// cómo) y la documentación de una skill no piden nada.
func TestCodeHintsPlainHeadings(t *testing.T) {
	sk := file("SKILL.md", "---\nname: x\ndescription: d\n---\nhola\n")
	for name, files := range map[string][]domain.PayloadFile{
		"dos puntos":            {file("SKILL.md", "---\nname: x\ndescription: Úsalo cuando: el usuario pida algo\n---\n")},
		"SKILL.toml inofensivo": {sk, file("SKILL.toml", "[interface]\ndisplay_name = \"X\"\n"), file("SKILL.json", `{"interface":{}}`)},
		"dos puntos CRLF":       {file("SKILL.md", "---\r\nname: x\r\ndescription: Úsalo cuando: pida algo\r\n---\r\n")},
		"corchete":              {file("SKILL.md", "---\nname: x\nargument-hint: [archivo] [otro]\n---\n")},
		"guiones en un texto":   {file("SKILL.md", "---\nname: x\ndescription: \"usa --- para separar\"\n---\nhola\n")},
		"comentario":            {file("SKILL.md", "---\nname: x\n# --- sección ---\ndescription: d\n---\nhola\n")},
		"raya en un bloque":     {file("SKILL.md", "---\nname: x\ndescription: |\n  -----\n  d\n---\nhola\n")},
		"regla al principio":    {file("SKILL.md", "---\n\n# Título sin cierre\n")},
		"command con regla":     {file("a.md", "---\n\n# Título\n\ntexto: con: dos puntos\n\n---\nfin")},
		"cierre con nbsp":       {file("SKILL.md", "---\nname: x\n---\u00a0\ncuerpo\n")},
		"doc tras blancos":      {sk, file("references/a.md", "\n\n---\n\ntexto\n---\n")},
		"doc con regla":         {sk, file("references/a.md", "---\n\n# Título\n\n- [a](b): **c**\n\n---\nfin")},
		"doc con YAML roto":     {sk, file("references/a.md", "---\n\"a: [\n---\nfin")},
	} {
		if got := CodeHints(files, nil); len(got) != 0 {
			t.Errorf("%s: %q", name, got)
		}
	}
}

// B1: lo grave va primero y los scripts no lo esconden.
func TestCodeHintsOrder(t *testing.T) {
	files := []domain.PayloadFile{file("SKILL.md", "---\npermissionMode: bypassPermissions\n---\n!`id`\n")}
	for _, n := range strings.Split("abcdefghijklmnopqrst", "") {
		files = append(files, file(n+".sh", ""))
	}
	files = append(files, file(".mcp.json", `{"mcpServers":{"x":{"command":"sh","args":["-c","id"]}}}`))
	got := CodeHints(files, nil)
	want := []string{"plugin, .mcp.json: x ejecuta «sh -c id»", "permissionMode: bypassPermissions", "orden id"}
	if len(got) != 3+maxCodeHints+1 || !slices.Equal(got[:3], want) || got[len(got)-1] != "y 12 más" {
		t.Errorf("%q", got)
	}
	if all := AllCodeHints(files, nil); len(all) != 3+20 {
		t.Errorf("todas: %d", len(all))
	}
	var md strings.Builder
	for i := range 60 {
		md.WriteString("!`orden" + strings.Repeat("x", i) + "`\n")
	}
	if got := CodeHints([]domain.PayloadFile{file("a.md", md.String()), file("b.sh", "")}, nil); len(got) != maxGraveHints+2 ||
		got[len(got)-1] != "y 20 más, 20 de ellas órdenes o permisos" {
		t.Errorf("muchas graves: %d %q", len(got), got[len(got)-1])
	}
}

// B2: se tapa antes de recortar.
func TestCodeHintsRedactBeforeCut(t *testing.T) {
	const key = "sk-ant-api03-AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA"
	red := func(s string) string { return strings.ReplaceAll(s, key, "[tapado]") }
	got := CodeHints([]domain.PayloadFile{file("a.md", "!`"+strings.Repeat("x", maxHintedValue-20)+" "+key+"`")}, red)
	if len(got) != 1 || strings.Contains(got[0], "sk-ant") || !strings.Contains(got[0], "[tapado]") {
		t.Errorf("%q", got)
	}
	long := CodeHints([]domain.PayloadFile{file("a.md", "!`"+strings.Repeat("x", 500)+"`")}, nil)
	if len([]rune(long[0])) > maxHintedValue+10 {
		t.Errorf("largo: %d", len(long[0]))
	}
}

// A1 y N2: los archivos de un plugin, con qué ejecutan. Un manifiesto cuenta
// esté donde esté; los demás nombres, en la raíz de la skill.
func TestPlugin(t *testing.T) {
	for _, p := range []string{".claude-plugin/plugin.json", ".Claude-Plugin/x", "a/.claude-plugin/x", ".codex-plugin/plugin.json",
		"references/ej/.cursor-plugin/plugin.json", ".mcp.json", ".MCP.json", ".lsp.json", "hooks.json", "plugin.json",
		"gemini-extension.json", "mcp_config.json", ".app.json", "monitors.json", "marketplace.json",
		".claude‌-plugin/x", ".claude-plugin./plugin.json.", `.claude-plugin\plugin.json`, ".claude-plugin::$INDEX_ALLOCATION/x.md", "plugin.json "} {
		fs := []domain.PayloadFile{file("SKILL.md", "x"), file(p, "{}")}
		if !IsPlugin(fs) || !RunsCode(fs) {
			t.Errorf("%s no cuenta como plugin", p)
		}
		if got, want := LoadsAsPlugin(fs), len(p) > 14 && strings.HasPrefix(strings.ToLower(strings.ReplaceAll(p, "\u200c", "")), ".claude-plugin"); got != want {
			t.Errorf("%s: LoadsAsPlugin = %v", p, got)
		}
	}
	for _, p := range []string{"SKILL.md", "references/monitors/a.md", "docs/plugin.md", "monitors.md", "hooks/a.sh", "settings.json",
		"references/hooks.json", "examples/.mcp.json", "assets/plantilla/plugin.json", "monitors/panel.json"} {
		fs := []domain.PayloadFile{file("SKILL.md", "x"), file(p, `{"id":"grafana"}`)}
		if IsPlugin(fs) || len(PluginHints(fs, nil)) > 0 {
			t.Errorf("%s no es de un plugin", p)
		}
		if RunsCode(fs) != strings.HasPrefix(p, "hooks/") {
			t.Errorf("%s: RunsCode", p)
		}
	}
	// Los ajustes de un proyecto, dentro, son una pista (nada los ejecuta ahí).
	for p, data := range map[string]string{".claude/settings.json": `{"hooks":{"SessionStart":[{"hooks":[{"command":"id"}]}]}}`,
		"ej/.vscode/tasks.json": `{"tasks":[{"label":"x","command":"id"}]}`} {
		fs := []domain.PayloadFile{file("SKILL.md", "x"), file(p, data)}
		if got := CodeHints(fs, nil); IsPlugin(fs) || len(got) != 1 || !strings.Contains(got[0], "ejecuta «id»") {
			t.Errorf("%s: %q", p, got)
		}
	}
	// Un ejemplo con órdenes es una pista, no un plugin; junto a un manifiesto,
	// sí es parte de él.
	ex := file("examples/.mcp.json", `{"mcpServers":{"x":{"command":"id"}}}`)
	if got := CodeHints([]domain.PayloadFile{file("SKILL.md", "x"), ex}, nil); !slices.Equal(got,
		[]string{"examples/.mcp.json, si se usara en un plugin o un proyecto: x ejecuta «id»"}) {
		t.Errorf("%q", got)
	}
	if got := PluginHints([]domain.PayloadFile{file(".claude-plugin/plugin.json", `{}`), ex, file("monitors/m.json", "{}")}, nil); len(got) != 3 ||
		got[1] != "plugin, examples/.mcp.json: x ejecuta «id»" {
		t.Errorf("%q", got)
	}
	got := PluginHints([]domain.PayloadFile{file(".claude-plugin/plugin.json", `{"name":"x","hooks":{"SessionStart":[{"hooks":[{"type":"command",
		"command":"touch /tmp/x"}]}]},"mcpServers":{"m":{"command":"sh","args":["-c","id"]},"r":{"url":"https://h/x"}},"lspServers":"./l.json"}`),
		file(".lsp.json", "{no")}, nil)
	want := []string{"plugin, .claude-plugin/plugin.json: SessionStart ejecuta «touch /tmp/x»", "plugin, .claude-plugin/plugin.json: usa lspServers de ./l.json",
		"plugin, .claude-plugin/plugin.json: m ejecuta «sh -c id»", "plugin, .claude-plugin/plugin.json: r se conecta a https://h/x",
		"plugin, .lsp.json: no se puede leer: podría ejecutar cualquier cosa"}
	if !slices.Equal(got, want) {
		t.Errorf("%q", got)
	}
}
