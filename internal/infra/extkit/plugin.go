package extkit

import (
	"encoding/json"
	"fmt"
	"path"
	"slices"
	"strings"
	"unicode"

	"copysse/internal/domain"
)

// Claude Code (2.1.333) adopta una carpeta de skills/ como plugin
// «<nombre>@skills-dir» solo si tiene .claude-plugin en su raíz (no baja a las
// subcarpetas): entonces sus hooks, servidores MCP y LSP y sus monitores
// arrancan al abrir la siguiente sesión, sin usar la skill. Codex y agy no
// adoptan plugins de sus carpetas de skills (0.172.0 y 1.5.8: lo hacen de las
// suyas de plugins), pero reconocen esos mismos archivos, y una skill copiada
// a ellos puede volver a Claude: la regla es la misma para las tres.
//
// Un manifiesto más abajo no se carga solo, pero es un plugin entero, listo
// para instalarse («/plugin marketplace add») o para volver a ser una skill:
// cuenta igual. Un hooks.json o un .mcp.json sin manifiesto, fuera de la raíz,
// es un ejemplo o una plantilla: solo se dice qué ejecutaría.

// pluginDirs son las carpetas de manifiesto, a cualquier nivel.
var pluginDirs = set(".claude-plugin", ".codex-plugin", ".cursor-plugin")

// pluginFiles son los archivos que un plugin carga solo. Hacen de la skill un
// plugin si están en su raíz.
var pluginFiles = set("plugin.json", ".mcp.json", ".lsp.json", ".app.json", "mcp_config.json", "hooks.json", "monitors.json",
	"gemini-extension.json", "marketplace.json")

// maxPluginHints limita lo que se enseña de un archivo de plugin.
const maxPluginHints = 40

// PluginPaths son los archivos de files que hacen de la carpeta un plugin.
func PluginPaths(files []domain.PayloadFile) []string {
	var out []string
	for _, f := range files {
		if segs := pathSegs(f.Path); inPluginDir(segs) || len(segs) == 1 && pluginFiles[segs[0]] {
			out = append(out, f.Path)
		}
	}
	return out
}

// IsPlugin dice si files es un plugin (o lo sería en alguna herramienta).
func IsPlugin(files []domain.PayloadFile) bool { return len(PluginPaths(files)) > 0 }

// LoadsAsPlugin dice si Claude Code cargaría files como un plugin, sola, desde
// su carpeta de skills.
func LoadsAsPlugin(files []domain.PayloadFile) bool {
	return slices.ContainsFunc(files, func(f domain.PayloadFile) bool {
		segs := pathSegs(f.Path)
		return len(segs) > 1 && segs[0] == ".claude-plugin"
	})
}

// pathSegs son las partes de p tal como las puede entender el disco de algún
// sistema: sin mayúsculas, con la barra de Windows, sin los caracteres que HFS+
// no distingue, sin flujos (nombre::$DATA) y sin puntos ni espacios al final.
func pathSegs(p string) []string {
	segs := strings.Split(strings.ReplaceAll(domain.NormalizeExtName(p), `\`, "/"), "/")
	for i, s := range segs {
		s, _, _ = strings.Cut(strings.Map(visible, s), ":")
		segs[i] = strings.TrimRight(s, " .")
	}
	return segs
}

// visible quita los caracteres de formato (ancho cero, dirección).
func visible(r rune) rune {
	if unicode.Is(unicode.Cf, r) {
		return -1
	}
	return r
}

func inPluginDir(segs []string) bool {
	return slices.ContainsFunc(segs, func(s string) bool { return pluginDirs[s] })
}

// isPluginPart dice si p lo cargaría un plugin: con un manifiesto al lado,
// estos nombres valen a cualquier nivel (y todo monitors/).
func isPluginPart(p string) bool {
	segs := pathSegs(p)
	return inPluginDir(segs) || pluginFiles[segs[len(segs)-1]] || len(segs) > 1 && segs[0] == "monitors"
}

// isProjectPart: ajustes de un proyecto (los de Claude Code y las tareas de VS
// Code). Dentro de una skill no se ejecutan; sí si alguien abre su carpeta
// como proyecto.
func isProjectPart(p string) bool {
	segs := pathSegs(p)
	if len(segs) < 2 {
		return false
	}
	switch dir, base := segs[len(segs)-2], segs[len(segs)-1]; dir {
	case ".claude":
		return base == "settings.json" || base == "settings.local.json"
	case ".vscode":
		return base == "tasks.json"
	}
	return false
}

// PluginHints dice qué ejecutaría sola la herramienta, sin usar la skill.
func PluginHints(files []domain.PayloadFile, red Redactor) []string {
	if !IsPlugin(files) {
		return nil
	}
	var out []string
	for _, f := range pluginFindings(files, red) {
		if f.sev == sevPlugin {
			out = append(out, f.text)
		}
	}
	return out
}

// pluginFindings son las pistas de cada archivo de plugin. Si no es un plugin,
// de los que lo parecen solo cuenta lo que ejecutarían.
func pluginFindings(files []domain.PayloadFile, red Redactor) []finding {
	plugin := IsPlugin(files)
	var out []finding
	for _, f := range files {
		if !isPluginPart(f.Path) && !isProjectPart(f.Path) {
			continue
		}
		what, runs := pluginActions(f, red)
		for _, w := range what {
			switch {
			case plugin && isPluginPart(f.Path):
				out = append(out, finding{sevPlugin, "plugin, " + f.Path + ": " + w})
			case runs:
				out = append(out, finding{sevScripts, f.Path + ", si se usara en un plugin o un proyecto: " + w})
			}
		}
	}
	return out
}

// pluginActions son las órdenes y las conexiones de un archivo de plugin; runs
// dice si trae alguna (o no se puede saber).
func pluginActions(f domain.PayloadFile, red Redactor) (what []string, runs bool) {
	if !strings.EqualFold(path.Ext(f.Path), ".json") {
		return []string{"es parte de un plugin"}, false
	}
	var doc any
	if err := json.Unmarshal(f.Data, &doc); err != nil {
		return []string{"no se puede leer: podría ejecutar cualquier cosa"}, true
	}
	w := &actionWalker{red: red}
	w.walk("", doc)
	if len(w.out) == 0 {
		return []string{"solo lo lleva un plugin"}, false
	}
	return w.out, true
}

// actionWalker busca en un JSON lo que se ejecuta («command» y sus «args») y
// a dónde se conecta («url»), y los archivos a los que remite.
type actionWalker struct {
	red Redactor
	out []string
}

func (w *actionWalker) add(format string, args ...any) {
	s := fmt.Sprintf(format, args...)
	switch {
	case len(w.out) < maxPluginHints && !slices.Contains(w.out, s):
		w.out = append(w.out, s)
	case len(w.out) == maxPluginHints:
		w.out = append(w.out, "y más")
	}
}

// refKeys son las claves que remiten a otro archivo del plugin.
var refKeys = set("hooks", "mcpservers", "lspservers", "monitors", "commands", "agents", "skills")

func (w *actionWalker) walk(key string, v any) {
	switch v := v.(type) {
	case map[string]any:
		w.object(key, v)
	case []any:
		for _, e := range v {
			w.walk(key, e)
		}
	case string:
		if refKeys[foldKey(key)] {
			w.add("usa %s de %s", key, w.red.short(v))
		}
	}
}

// object mira un objeto; key es la clave bajo la que está (el evento de un
// hook, el nombre de un servidor).
func (w *actionWalker) object(key string, m map[string]any) {
	if cmd := commandText(m); cmd != "" {
		w.add("%s ejecuta «%s»", label(key), w.red.short(cmd))
	}
	for _, k := range sortedKeys(m) {
		switch s, isText := m[k].(string); {
		case isText && foldKey(k) == "url":
			w.add("%s se conecta a %s", label(key), w.red.short(s))
		case foldKey(k) == "hooks" && key != "":
			w.walk(key, m[k]) // los grupos de un evento: el evento manda
		default:
			w.walk(k, m[k])
		}
	}
}

func label(key string) string {
	if key == "" {
		return "el plugin"
	}
	return key
}

// commandText es «command» con sus «args».
func commandText(m map[string]any) string {
	var parts []string
	for _, k := range []string{"command", "args"} {
		switch v := m[k].(type) {
		case string:
			parts = append(parts, v)
		case []any:
			for _, e := range v {
				parts = append(parts, fmt.Sprint(e))
			}
		}
	}
	if m["command"] == nil {
		return ""
	}
	return strings.Join(parts, " ")
}
