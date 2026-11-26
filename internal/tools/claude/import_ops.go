package claude

import (
	"path"
	"path/filepath"
	"strings"

	"copysse/internal/domain"
	"copysse/internal/fsplan"
	"copysse/internal/infra/pathmap"
)

// cwdKeys: se traduce el cwd de primer nivel de cada línea y la carpeta de
// trabajo de la foto del entorno (registro attachment de tipo environment);
// los cwd anidados en otros sitios (p. ej. dentro de message) se conservan.
var cwdKeys = []pathmap.KeyPath{{"cwd"}, {"attachment", "snapshot", "workingDirectory"}}

// memoryIndex es el índice de la memoria, que se fusiona por líneas.
const memoryIndex = "MEMORY.md"

// mapper traduce rutas del origen al destino: primero la carpeta de
// lanzamiento (para que caiga exactamente en DestCwd) y después la raíz del
// proyecto (para los cwd de otras subcarpetas).
func (im *importer) mapper() pathmap.Mapper {
	src := im.m.Project
	return pathmap.New(pathmap.Pair{From: src.Cwd, To: im.dest.Cwd}, pathmap.Pair{From: src.Root, To: im.dest.Root})
}

// jsonlTransform reescribe el cwd de los .jsonl si hay que traducir rutas.
func (im *importer) jsonlTransform(name string) fsplan.Transform {
	if !im.rewrite || !strings.HasSuffix(name, ".jsonl") {
		return nil
	}
	return pathmap.JSONL(cwdKeys, im.mapper())
}

// sessionOps instala cada .jsonl (FailIfExists, o Replace con Force) y su
// carpeta hermana entera (se sustituye como una unidad, con respaldo).
func (im *importer) sessionOps() {
	pol := fsplan.FailIfExists
	if im.req.Force {
		pol = fsplan.Replace
	}
	for _, s := range im.m.Sessions {
		name := s.ID + ".jsonl"
		im.add(fsplan.Put{Dst: filepath.Join(im.projDir, name), Src: im.bundlePath(path.Join(bundleSessions, name)),
			Policy: pol, Transform: im.jsonlTransform(name)})
		side := im.bundlePath(path.Join(bundleSessions, s.ID))
		if isDir(side) {
			im.add(fsplan.PutTree{Dst: filepath.Join(im.projDir, s.ID), Src: side, Policy: fsplan.Replace,
				Transform: im.jsonlTransform})
		}
	}
}

// checkpointOps instala file-history/<id> solo con WithCheckpoints: un
// paquete hostil podría meter archivos en /rewind. Se mira lo que trae de
// verdad el paquete, no lo que diga el manifiesto.
func (im *importer) checkpointOps() {
	dir := filepath.Join(im.home, "file-history")
	has := false
	for _, s := range im.m.Sessions {
		src := im.bundlePath(path.Join(bundleCheckpoints, s.ID))
		if !isDir(src) {
			continue
		}
		has = true
		if im.req.WithCheckpoints {
			im.add(fsplan.PutTree{Dst: filepath.Join(dir, s.ID), Src: src, Policy: fsplan.Replace})
		}
	}
	switch {
	case has:
		im.item(domain.ImportItem{Kind: domain.ItemCheckpoints, Dest: dir, Skipped: !im.req.WithCheckpoints})
	case im.req.WithCheckpoints:
		im.warn(domain.WarnGeneric, "pediste --with-checkpoints pero el paquete no trae checkpoints")
	}
}

// memoryOps aplica la memoria solo con WithMemory (un paquete hostil podría
// meter instrucciones en la memoria de cualquier proyecto), en la carpeta de
// la raíz del proyecto: MEMORY.md se fusiona añadiendo las líneas que
// falten y los demás archivos nunca pisan uno existente.
func (im *importer) memoryOps() error {
	src := im.bundlePath(bundleMemory)
	has := hasFiles(src)
	switch {
	case !has:
		if im.req.WithMemory {
			im.warn(domain.WarnGeneric, "pediste --with-memory pero el paquete no trae memoria")
		}
		return nil
	case !im.req.WithMemory:
		im.item(domain.ImportItem{Kind: domain.ItemMemory, Skipped: true})
		return nil
	}
	enc, err := projectDirName(im.home, im.dest.Root)
	if err != nil {
		im.warn(domain.WarnGeneric, "la ruta del proyecto es muy larga y no encontré su carpeta: no copio la memoria")
		return nil
	}
	dst := filepath.Join(projectsDir(im.home), enc, "memory")
	files, err := regularFiles(src)
	if err != nil {
		return err
	}
	for _, rel := range files {
		im.add(memoryOp(filepath.Join(src, filepath.FromSlash(rel)), filepath.Join(dst, filepath.FromSlash(rel)), rel))
	}
	im.item(domain.ImportItem{Kind: domain.ItemMemory, Dest: dst, Merge: true})
	return nil
}

func memoryOp(src, dst, rel string) fsplan.Op {
	if rel == memoryIndex {
		return fsplan.AppendMissingLines{Dst: dst, Src: src}
	}
	return fsplan.Put{Dst: dst, Src: src, Policy: fsplan.KeepExisting}
}

func (im *importer) add(op fsplan.Op) { im.plan.Install.Ops = append(im.plan.Install.Ops, op) }

func (im *importer) item(it domain.ImportItem) {
	im.plan.Summary.Items = append(im.plan.Summary.Items, it)
}
