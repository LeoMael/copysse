package claude

import (
	"fmt"
	"io/fs"
	"path"
	"path/filepath"
	"strings"

	"copysse/internal/domain"
	"copysse/internal/fsplan"
	"copysse/internal/infra/extfs"
	"copysse/internal/infra/extkit"
)

// extTarget es lo que se instalará de una extensión: dónde y con qué
// archivos (ya validados y en forma canónica).
type extTarget struct {
	dest  string // carpeta (skill) o archivo (command, agent, regla)
	tree  bool   // dest es una carpeta con varios archivos
	files []domain.PayloadFile
	// reason no vacío = no se puede instalar en Claude (ExtUnsupported).
	reason string
}

// hash es el del contenido que se instalaría.
func (tg extTarget) hash() string { return extkit.HashTree(tg.files) }

// ops describe la escritura de cada archivo con su contenido en línea.
// stale son archivos que había en el destino y ya no están: con Replace van
// al respaldo para no dejar restos de la versión anterior.
func (tg extTarget) ops(pol fsplan.Policy, stale []string) []fsplan.Op {
	var ops []fsplan.Op
	for _, f := range tg.files {
		dst := tg.dest
		if tg.tree {
			dst = filepath.Join(tg.dest, filepath.FromSlash(f.Path))
		}
		ops = append(ops, fsplan.Put{Dst: dst, Data: f.Data, Perm: filePerm(f), Policy: pol})
	}
	if pol == fsplan.Replace {
		for _, rel := range stale {
			ops = append(ops, fsplan.MoveToBackup{Path: filepath.Join(tg.dest, filepath.FromSlash(rel))})
		}
	}
	return ops
}

func filePerm(f domain.PayloadFile) fs.FileMode {
	if f.Executable() {
		return 0o755
	}
	return 0o644
}

// prepare valida la carga y decide su destino. Un nombre o una ruta que
// salga de su carpeta es un error; lo que Claude no admite es un reason.
func (pl *extPlanner) prepare(p domain.ExtPayload) (extTarget, error) {
	if err := validExtName(p.Ext.Kind, p.Ext.Name); err != nil {
		return extTarget{}, err
	}
	tg, err := pl.prepareKind(p)
	if err != nil || tg.dest == "" {
		return tg, err
	}
	root := pl.base.dir
	if p.Ext.Kind == domain.ExtRule {
		root = pl.base.ruleDir
	}
	if !extfs.IsUnder(root, tg.dest) {
		return extTarget{}, fmt.Errorf("el destino %s sale de %s: %w", tg.dest, root, extkit.ErrInvalidName)
	}
	return tg, nil
}

func (pl *extPlanner) prepareKind(p domain.ExtPayload) (extTarget, error) {
	name := p.Ext.Name
	switch p.Ext.Kind {
	case domain.ExtSkill:
		files, err := extkit.CleanTree(p.Files)
		if err != nil {
			return extTarget{}, err
		}
		if _, ok := extkit.FindFile(files, skillFileName); !ok {
			return extTarget{}, fmt.Errorf("la skill no trae %s", skillFileName)
		}
		return extTarget{dest: filepath.Join(pl.base.skillsDir(), name), tree: true, files: files}, nil
	case domain.ExtCommand:
		return docTarget(p, filepath.Join(pl.base.commandsDir(), filepath.FromSlash(name)+mdExt), path.Base(name)+mdExt)
	case domain.ExtAgent:
		return pl.agentTarget(p)
	}
	return pl.ruleTarget(p)
}

// ruleTarget: solo las instrucciones globales tienen sitio en Claude Code
// (CLAUDE.md); otra regla (p. ej. una de rules/ de agy) no es ese archivo y
// copiarla encima lo dejaría con el contenido equivocado.
func (pl *extPlanner) ruleTarget(p domain.ExtPayload) (extTarget, error) {
	if !extkit.IsGlobalRule(p) {
		return extTarget{reason: fmt.Sprintf(
			"esta herramienta solo admite una regla global (%s) y %q no son esas instrucciones; pásala a mano o usa rules/…",
			ruleFileName, p.Ext.Name)}, nil
	}
	return docTarget(p, pl.base.ruleFile(), domain.ExtInstructionsFile)
}

// agentTarget: solo se instalan agentes de Claude; los de otra herramienta
// usan otros nombres de herramientas y de modelos, y copiarlos los dejaría
// rotos sin que se note.
func (pl *extPlanner) agentTarget(p domain.ExtPayload) (extTarget, error) {
	dest := filepath.Join(pl.base.agentsDir(), p.Ext.Name+mdExt)
	if p.Ext.Tool != domain.ToolClaude {
		return extTarget{dest: dest, reason: fmt.Sprintf("los agentes de %s no se convierten: los nombres de herramientas y de modelos son distintos en Claude Code", toolLabel(p.Ext.Tool))}, nil
	}
	tg, err := docTarget(p, dest, p.Ext.Name+mdExt)
	if err != nil {
		return tg, err
	}
	fm, _, err := extkit.Parse(tg.files[0].Data)
	if err != nil {
		return extTarget{}, fmt.Errorf("el encabezado del agente: %w", err)
	}
	if got, _ := fm.Get("name"); domain.NormalizeExtName(strings.TrimSpace(got)) != domain.NormalizeExtName(p.Ext.Name) {
		return extTarget{}, fmt.Errorf("el name del encabezado (%q) no coincide con el del agente", got)
	}
	return tg, nil
}

func toolLabel(id domain.ToolID) string {
	if id == "" {
		return "otra herramienta"
	}
	return string(id)
}

// docTarget es el destino de una extensión de un solo archivo: la carga debe
// traer exactamente uno.
func docTarget(p domain.ExtPayload, dest, canon string) (extTarget, error) {
	files, err := extkit.CleanTree(p.Files)
	if err != nil {
		return extTarget{}, err
	}
	if len(files) != 1 {
		return extTarget{}, fmt.Errorf("un %s lleva un solo archivo y trae %d", p.Ext.Kind, len(files))
	}
	return extTarget{dest: dest, files: singleFile(canon, files[0].Data)}, nil
}
