package tools_test

// Coherencia entre los tres adaptadores de extensiones: lo que lee
// ReadExtensions de una herramienta lo instala PlanExtensionInstall de otra,
// sobre carpetas temporales y con el instalador real. Así se ve, por cada
// par (y de una herramienta a sí misma), qué se instala, qué no se admite y
// qué avisos de pérdida salen.

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"copysse/internal/app"
	"copysse/internal/domain"
	"copysse/internal/fsplan"
	"copysse/internal/infra/extfs"
	"copysse/internal/infra/installer"
	"copysse/internal/tools/agy"
	"copysse/internal/tools/claude"
	"copysse/internal/tools/codex"
)

// side es una cuenta de una herramienta en una carpeta temporal.
type side struct {
	id   domain.ToolID
	tool app.Tool
	acc  domain.Account
	// cfg es la raíz de las extensiones (la carpeta de la cuenta, o
	// ~/.gemini/config en agy); ruleFile, el archivo de la regla global.
	cfg      string
	ruleFile string
}

func newSide(t *testing.T, id domain.ToolID, label string) side {
	t.Helper()
	base := t.TempDir()
	s := side{id: id}
	switch id {
	case domain.ToolClaude:
		home := filepath.Join(base, "home", ".claude-"+label)
		s.tool = claude.New(claude.Options{})
		s.acc = domain.Account{Tool: id, Name: label, Home: home}
		s.cfg, s.ruleFile = home, filepath.Join(home, "CLAUDE.md")
	case domain.ToolCodex:
		home := filepath.Join(base, "codex-"+label)
		s.tool = &codex.Tool{UserHome: filepath.Join(base, "home")}
		s.acc = domain.Account{Tool: id, Name: label, Home: home}
		s.cfg, s.ruleFile = home, filepath.Join(home, "AGENTS.md")
	default:
		gem := filepath.Join(base, "gemini")
		s.tool = &agy.Tool{ConfigDir: filepath.Join(gem, "config")}
		s.acc = domain.Account{Tool: id, Name: label, Home: filepath.Join(gem, "antigravity-cli")}
		s.cfg, s.ruleFile = filepath.Join(gem, "config"), filepath.Join(gem, "GEMINI.md")
	}
	for _, d := range []string{s.acc.Home, s.cfg} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	return s
}

func put(t *testing.T, p, data string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(data), 0o644); err != nil {
		t.Fatal(err)
	}
}

const (
	instructionsText = "# Reglas\nResponde en español.\n"
	claudeSkill      = "---\nname: alpha\ndescription: Hace alfa\nallowed-tools: Read\n---\ncuerpo\n"
	codexSkill       = "---\nname: alpha\ndescription: Hace alfa\n---\ncuerpo\n"
	claudeCommand    = "---\ndescription: Saluda\nallowed-tools: Bash\n---\nDi hola a $ARGUMENTS\n"
	codexCommand     = "---\ndescription: Saluda\nargument-hint: NOMBRE\n---\nDi hola a $1\n"
	agentText        = "---\nname: revisor\ndescription: Revisa código\n---\nRevisa.\n"
)

// seed deja en la cuenta una skill alpha, la regla global y, donde la
// herramienta lo tiene, un command hola y un agent revisor.
func (s side) seed(t *testing.T) {
	t.Helper()
	put(t, s.ruleFile, instructionsText)
	switch s.id {
	case domain.ToolClaude:
		put(t, filepath.Join(s.cfg, "skills", "alpha", "SKILL.md"), claudeSkill)
		put(t, filepath.Join(s.cfg, "commands", "hola.md"), claudeCommand)
		put(t, filepath.Join(s.cfg, "agents", "revisor.md"), agentText)
	case domain.ToolCodex:
		put(t, filepath.Join(s.cfg, "skills", "alpha", "SKILL.md"), codexSkill)
		put(t, filepath.Join(s.cfg, "skills", "alpha", "agents", "openai.yaml"), "interface:\n  display_name: Alpha\n")
		put(t, filepath.Join(s.cfg, "prompts", "hola.md"), codexCommand)
	default:
		put(t, filepath.Join(s.cfg, "skills", "alpha", "SKILL.md"), codexSkill)
		put(t, filepath.Join(s.cfg, "agents", "revisor.md"), agentText)
	}
}

// move lee ref de src, planifica su instalación en dst y devuelve el plan.
func move(t *testing.T, src, dst side, ref domain.ExtRef) (*app.ExtInstallPlan, error) {
	t.Helper()
	ps, _, err := src.tool.(app.ExtensionReader).ReadExtensions(t.Context(), src.acc, []domain.ExtRef{ref})
	if err != nil {
		return nil, err
	}
	return dst.tool.(app.ExtensionWriter).PlanExtensionInstall(t.Context(), dst.acc, ps, app.ExtInstallRequest{})
}

func apply(t *testing.T, p *app.ExtInstallPlan) {
	t.Helper()
	backup := filepath.Join(t.TempDir(), "respaldo")
	if _, err := (installer.Installer{}).Apply(t.Context(), p.Install, fsplan.ApplyOptions{BackupRoot: backup}); err != nil {
		t.Fatal(err)
	}
}

func hasCode(ws []domain.Warning, code string) bool {
	for _, w := range ws {
		if w.Code == code {
			return true
		}
	}
	return false
}

func findRow(t *testing.T, s side, key string) (domain.Extension, bool) {
	t.Helper()
	l, err := s.tool.(app.ExtensionCatalog).ListExtensions(t.Context(), s.acc, app.ExtQuery{})
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range l.Items {
		if e.Key == key {
			return e, true
		}
	}
	return domain.Extension{}, false
}

var allTools = []domain.ToolID{domain.ToolClaude, domain.ToolCodex, domain.ToolAgy}

// pairs recorre los 9 pares (6 entre herramientas y 3 de una a sí misma en
// otra cuenta).
func pairs(t *testing.T, f func(t *testing.T, src, dst side)) {
	t.Helper()
	for _, a := range allTools {
		for _, b := range allTools {
			t.Run(string(a)+"->"+string(b), func(t *testing.T) {
				src, dst := newSide(t, a, "origen"), newSide(t, b, "destino")
				src.seed(t)
				f(t, src, dst)
			})
		}
	}
}

// Todas las skills viajan entre cualquier par. Avisa de pérdida quien
// recibe algo que su herramienta no usa: allowed-tools de Claude, y el
// agents/openai.yaml de Codex.
func TestTransferSkill(t *testing.T) {
	lossy := map[[2]domain.ToolID]bool{
		{domain.ToolClaude, domain.ToolCodex}: true, {domain.ToolClaude, domain.ToolAgy}: true,
		{domain.ToolCodex, domain.ToolClaude}: true, {domain.ToolCodex, domain.ToolAgy}: true,
	}
	pairs(t, func(t *testing.T, src, dst side) {
		pl, err := move(t, src, dst, domain.ExtRef{Kind: domain.ExtSkill, Name: "alpha"})
		if err != nil {
			t.Fatal(err)
		}
		if it := pl.Summary.Items[0]; it.Key != "skill:alpha" || it.Action != app.ExtInstall {
			t.Fatalf("item = %+v", it)
		}
		if got, want := hasCode(pl.Warnings, domain.WarnLossy), lossy[[2]domain.ToolID{src.id, dst.id}]; got != want {
			t.Errorf("WarnLossy = %v, se espera %v: %+v", got, want, pl.Warnings)
		}
		if dst.id == domain.ToolAgy {
			if got, want := hasCode(pl.Warnings, domain.WarnShared), dst.acc.IsMain(); got != want {
				t.Errorf("agy WarnShared = %v, se espera %v: %+v", got, want, pl.Warnings)
			}
		}
		apply(t, pl)
		if _, ok := findRow(t, dst, "skill:alpha"); !ok {
			t.Error("la skill instalada no aparece en el catálogo del destino")
		}
	})
}

// Solo Claude y Codex tienen commands; en agy son skills. agy no es origen
// de commands.
func TestTransferCommand(t *testing.T) {
	pairs(t, func(t *testing.T, src, dst side) {
		pl, err := move(t, src, dst, domain.ExtRef{Kind: domain.ExtCommand, Name: "hola"})
		if src.id == domain.ToolAgy {
			if err == nil {
				t.Fatal("agy no tiene commands: leerlos debe fallar")
			}
			return
		}
		if err != nil {
			t.Fatal(err)
		}
		if it := pl.Summary.Items[0]; it.Key != "command:hola" || it.Action != app.ExtInstall {
			t.Fatalf("item = %+v", it)
		}
		cross := src.id != dst.id
		if got := hasCode(pl.Warnings, domain.WarnLossy); got != (cross && dst.id != domain.ToolClaude) {
			t.Errorf("WarnLossy = %v: %+v", got, pl.Warnings)
		}
		apply(t, pl)
		want := "command:hola"
		if dst.id == domain.ToolAgy {
			want = "skill:hola" // agy convierte el command en skill
		}
		if _, ok := findRow(t, dst, want); !ok {
			t.Errorf("falta %s en el destino", want)
		}
	})
}

// Los agents solo se instalan en la misma herramienta (o agy a agy): cada
// una usa nombres propios de herramientas y modelos.
func TestTransferAgent(t *testing.T) {
	pairs(t, func(t *testing.T, src, dst side) {
		if src.id == domain.ToolCodex {
			return // Codex no tiene agents
		}
		pl, err := move(t, src, dst, domain.ExtRef{Kind: domain.ExtAgent, Name: "revisor"})
		if err != nil {
			t.Fatal(err)
		}
		want := app.ExtUnsupported
		if src.id == dst.id {
			want = app.ExtInstall
		}
		if it := pl.Summary.Items[0]; it.Action != want {
			t.Errorf("acción = %s, se espera %s (%s)", it.Action, want, it.Reason)
		}
	})
}

// La regla global tiene el mismo nombre y la misma clave en las tres
// herramientas, va al archivo principal de la herramienta de destino y su
// hash no depende de dónde estaba.
func TestTransferGlobalRule(t *testing.T) {
	dests := map[domain.ToolID]string{}
	pairs(t, func(t *testing.T, src, dst side) {
		row, ok := findRow(t, src, "rule:instructions")
		if !ok || row.Name != domain.ExtNameInstructions || row.Path != src.ruleFile {
			t.Fatalf("catálogo de %s: %+v", src.id, row)
		}
		pl, err := move(t, src, dst, domain.ExtRef{Kind: domain.ExtRule, Name: domain.ExtNameInstructions})
		if err != nil {
			t.Fatal(err)
		}
		it := pl.Summary.Items[0]
		if it.Key != "rule:instructions" || it.Action != app.ExtInstall || it.Dest != dst.ruleFile {
			t.Fatalf("item = %+v, destino esperado %s", it, dst.ruleFile)
		}
		if hasCode(pl.Warnings, domain.WarnLossy) {
			t.Errorf("la regla global no pierde nada: %+v", pl.Warnings)
		}
		apply(t, pl)
		got, ok := findRow(t, dst, "rule:instructions")
		if !ok || got.Hash != row.Hash {
			t.Errorf("destino %+v, hash esperado %s", got, row.Hash)
		}
		dests[dst.id] = got.Hash
		if b, _ := os.ReadFile(dst.ruleFile); string(b) != instructionsText {
			t.Errorf("%s = %q", dst.ruleFile, b)
		}
	})
	if len(dests) != 3 {
		t.Fatalf("destinos = %v", dests)
	}
	for id, h := range dests {
		if h != dests[domain.ToolClaude] {
			t.Errorf("el hash de la regla en %s es distinto: %s", id, h)
		}
	}
}

// Con un destino que ya tiene otras instrucciones se conserva; el mismo
// contenido es ExtSame; y los nombres antiguos (CLAUDE.md, AGENTS.md,
// GEMINI.md) siguen siendo válidos al instalar.
func TestTransferGlobalRuleKeepAndLegacyNames(t *testing.T) {
	for _, b := range allTools {
		dst := newSide(t, b, "destino")
		put(t, dst.ruleFile, "mis propias reglas\n")
		for _, a := range allTools {
			src := newSide(t, a, "origen")
			src.seed(t)
			pl, err := move(t, src, dst, domain.ExtRef{Kind: domain.ExtRule, Name: domain.ExtNameInstructions})
			if err != nil {
				t.Fatal(err)
			}
			if it := pl.Summary.Items[0]; it.Action != app.ExtKeep || len(pl.Install.Ops) != 0 {
				t.Errorf("%s->%s: con otras reglas se conserva: %+v", a, b, it)
			}
		}
		ps := []domain.ExtPayload{}
		for _, legacy := range []string{"CLAUDE.md", "AGENTS.md", "GEMINI.md"} {
			ps = append(ps, domain.ExtPayload{
				Ext:   domain.Extension{Tool: domain.ToolClaude, Kind: domain.ExtRule, Name: legacy, Origin: domain.OriginUser},
				Files: []domain.PayloadFile{{Path: legacy, Mode: 0o644, Data: []byte("mis propias reglas\n")}}})
		}
		for _, p := range ps {
			pl, err := dst.tool.(app.ExtensionWriter).PlanExtensionInstall(t.Context(), dst.acc, []domain.ExtPayload{p}, app.ExtInstallRequest{})
			if err != nil {
				t.Fatal(err)
			}
			if it := pl.Summary.Items[0]; it.Action != app.ExtSame || it.Dest != dst.ruleFile {
				t.Errorf("%s con el nombre antiguo %s: %+v", b, p.Ext.Name, it)
			}
		}
	}
}

// agy tiene dos archivos de reglas sueltas: GEMINI.md (la global,
// "instructions") y AGENTS.md (otra regla, con su propio nombre). Pasadas
// juntas a Claude o Codex, solo la global va al archivo principal; la otra
// sale como ExtUnsupported con el motivo, sea cual sea el orden del lote.
func TestTransferAgyTwoRulesOnlyGlobalReachesMainFile(t *testing.T) {
	for _, dstID := range []domain.ToolID{domain.ToolClaude, domain.ToolCodex} {
		for _, reversed := range []bool{false, true} {
			src, dst := newSide(t, domain.ToolAgy, "origen"), newSide(t, dstID, "destino")
			src.seed(t)
			put(t, filepath.Join(filepath.Dir(src.cfg), "AGENTS.md"), "Otra regla de agy\n")
			ps, _, err := src.tool.(app.ExtensionReader).ReadExtensions(t.Context(), src.acc, []domain.ExtRef{
				{Kind: domain.ExtRule, Name: domain.ExtNameInstructions}, {Kind: domain.ExtRule, Name: "AGENTS.md"}})
			if err != nil || len(ps) != 2 {
				t.Fatalf("leer las dos reglas de agy: %d, %v", len(ps), err)
			}
			if reversed {
				ps[0], ps[1] = ps[1], ps[0]
			}
			pl, err := dst.tool.(app.ExtensionWriter).PlanExtensionInstall(t.Context(), dst.acc, ps, app.ExtInstallRequest{})
			if err != nil {
				t.Fatal(err)
			}
			acts := map[string]app.ExtInstallItem{}
			for _, it := range pl.Summary.Items {
				acts[it.Key] = it
			}
			if g := acts["rule:instructions"]; g.Action != app.ExtInstall || g.Dest != dst.ruleFile {
				t.Errorf("%s (invertido=%v): la global = %+v", dstID, reversed, g)
			}
			other := acts["rule:agents.md"]
			if other.Action != app.ExtUnsupported || !strings.Contains(other.Reason, "solo admite una regla global") {
				t.Errorf("%s (invertido=%v): la otra regla = %+v", dstID, reversed, other)
			}
			apply(t, pl)
			if b, _ := os.ReadFile(dst.ruleFile); string(b) != instructionsText {
				t.Errorf("%s (invertido=%v): el archivo principal = %q", dstID, reversed, b)
			}
		}
	}
}

// Los permisos de lo que llega de un paquete nunca se respetan tal cual: ni
// setuid/setgid/sticky ni 0777. Solo se distingue "ejecutable" (0755) de
// "no" (0644), en cualquier herramienta de destino.
func TestInstallNormalizesFileModes(t *testing.T) {
	modes := map[string]uint32{"SKILL.md": 0o666, "scripts/suid.sh": 0o4755, "scripts/all.sh": 0o777, "scripts/sticky.sh": 0o1700}
	want := map[string]os.FileMode{"SKILL.md": 0o644, "scripts/suid.sh": 0o755, "scripts/all.sh": 0o755, "scripts/sticky.sh": 0o755}
	p := domain.ExtPayload{Ext: domain.Extension{Tool: domain.ToolClaude, Kind: domain.ExtSkill, Name: "perm", Origin: domain.OriginUser}}
	for path, mode := range modes {
		data := "echo hola"
		if path == "SKILL.md" {
			data = "---\nname: perm\ndescription: d\n---\ncuerpo\n"
		}
		p.Files = append(p.Files, domain.PayloadFile{Path: path, Mode: mode, Data: []byte(data)})
	}
	for _, id := range allTools {
		dst := newSide(t, id, "destino")
		pl, err := dst.tool.(app.ExtensionWriter).PlanExtensionInstall(t.Context(), dst.acc, []domain.ExtPayload{p}, app.ExtInstallRequest{})
		if err != nil {
			t.Fatal(err)
		}
		n := 0
		for _, op := range pl.Install.Ops {
			put, ok := op.(fsplan.Put)
			if !ok {
				continue
			}
			rel, _ := filepath.Rel(filepath.Join(filepath.Dir(put.Dst), ".."), put.Dst)
			for path, perm := range want {
				if strings.HasSuffix(filepath.ToSlash(put.Dst), "/"+path) {
					n++
					if put.Perm != perm {
						t.Errorf("%s: %s se instalaría con %o, se esperaba %o (%s)", id, path, put.Perm, perm, rel)
					}
				}
			}
		}
		if n != len(want) {
			t.Errorf("%s: %d archivos con permiso comprobado, se esperaban %d: %+v", id, n, len(want), pl.Install.Ops)
		}
	}
}

// Un nombre hostil nunca se convierte en una escritura fuera de la carpeta de
// la herramienta: o es un error, o la extensión se descarta; jamás un Put
// fuera de la raíz de la cuenta.
func TestHostileNamesNeverEscapeTheAccount(t *testing.T) {
	names := []string{"..", "../x", "a/../../x", "/etc/cron.d/x", `..\x`, "C:\\x", "a\u2215b", "a\uff0fb", "con", "NUL", "x\x00y", "a\u202eb"}
	kinds := []domain.ExtKind{domain.ExtSkill, domain.ExtCommand, domain.ExtAgent, domain.ExtRule}
	for _, id := range allTools {
		dst := newSide(t, id, "destino")
		roots := []string{dst.acc.Home, dst.cfg, filepath.Dir(dst.ruleFile)}
		for _, kind := range kinds {
			for _, name := range names {
				p := domain.ExtPayload{Ext: domain.Extension{Tool: domain.ToolClaude, Kind: kind, Name: name, Origin: domain.OriginUser},
					Files: []domain.PayloadFile{{Path: "SKILL.md", Mode: 0o644, Data: []byte("---\nname: x\ndescription: d\n---\nx\n")}}}
				pl, err := dst.tool.(app.ExtensionWriter).PlanExtensionInstall(t.Context(), dst.acc, []domain.ExtPayload{p}, app.ExtInstallRequest{})
				if err != nil {
					continue
				}
				for _, op := range pl.Install.Ops {
					put, ok := op.(fsplan.Put)
					if !ok {
						continue
					}
					inside := false
					for _, r := range roots {
						inside = inside || extfs.IsUnder(r, put.Dst)
					}
					if !inside {
						t.Errorf("%s: %s %q escribiría en %s, fuera de la cuenta", id, kind, name, put.Dst)
					}
				}
			}
		}
	}
}
