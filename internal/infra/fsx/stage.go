package fsx

import (
	"bytes"
	"context"
	"crypto/sha256"
	"fmt"
	"hash"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"time"

	"copysse/internal/fsplan"
	"copysse/internal/infra/scratch"
)

// stager prepara las salidas en carpetas temporales junto a cada destino.
type stager struct {
	dry  bool
	dirs map[string]string // carpeta existente → carpeta temporal en ella
	all  []func() error    // borran las carpetas temporales
	n    int
}

func newStager(dry bool) *stager { return &stager{dry: dry, dirs: map[string]string{}} }

// cleanup borra las carpetas temporales (lo ya instalado salió de ellas).
func (s *stager) cleanup() {
	for _, done := range s.all {
		_ = done()
	}
}

const stagePrefix = ".copysse-stage-"

// staleStages son las carpetas que dejó junto al destino una instalación que
// murió a medias (SIGKILL, un corte): se borran al preparar otra ahí. Las de
// una versión anterior, sin marca, no.
var staleStages = scratch.Rule{Prefix: stagePrefix, MaxAge: 24 * time.Hour}

// newPath reserva una ruta temporal en el mismo sistema de archivos que dst:
// dentro de su antepasado más cercano que exista, sin crear nada visible en
// el destino.
func (s *stager) newPath(dst string) (string, error) {
	anc := existingAncestor(filepath.Dir(dst))
	sd, ok := s.dirs[anc]
	if !ok {
		scratch.Sweep(anc, time.Now(), staleStages)
		d, done, err := scratch.New(anc, stagePrefix)
		if err != nil {
			return "", fmt.Errorf("no pude preparar una carpeta temporal en %s: %w", anc, err)
		}
		s.dirs[anc], sd = d, d
		s.all = append(s.all, done)
	}
	s.n++
	return filepath.Join(sd, strconv.Itoa(s.n)), nil
}

func existingAncestor(dir string) string {
	for {
		if fi, err := os.Stat(dir); err == nil && fi.IsDir() {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return dir
		}
		dir = parent
	}
}

// stageAll prepara todos los elementos y decide qué hacer con cada uno. Si
// alguno aborta el plan (FailIfExists, SkipIfSame distinto), devuelve error
// con todos los casos.
func (s *stager) stageAll(ctx context.Context, items []*item, res *fsplan.Result) error {
	var exists, conflicts []string
	for _, it := range items {
		if err := ctx.Err(); err != nil {
			return fmt.Errorf("cancelado al preparar: %w", err)
		}
		if err := s.stage(it, res); err != nil {
			return err
		}
		recordDecision(it, res, &exists, &conflicts)
	}
	return abortError(exists, conflicts)
}

func recordDecision(it *item, res *fsplan.Result, exists, conflicts *[]string) {
	switch it.decision {
	case dWrite:
		addStats(&res.Stats, it.stats)
		if it.kind == kindAppend {
			if res.Added == nil {
				res.Added = map[string]int{}
			}
			res.Added[it.dst] = it.added
		}
	case dSkip:
		res.Skipped = append(res.Skipped, it.dst)
	case dConflict:
		res.Conflicts = append(res.Conflicts, it.dst)
	case dFail:
		res.Conflicts = append(res.Conflicts, it.dst)
		if it.policy == fsplan.FailIfExists {
			*exists = append(*exists, it.dst)
		} else {
			*conflicts = append(*conflicts, it.dst)
		}
	}
}

func (s *stager) stage(it *item, res *fsplan.Result) error {
	fi, err := os.Lstat(it.dst)
	if err != nil && !errIsNotExist(err) {
		return fmt.Errorf("no puedo comprobar %s: %w", it.dst, err)
	}
	it.exists = err == nil
	switch it.kind {
	case kindTree:
		it.decision = dWrite
		return s.stageTree(it, res)
	case kindAppend:
		return s.stageAppend(it, fi)
	case kindMove:
		it.decision = dSkip
		if it.exists {
			it.decision = dWrite
		}
		return nil
	}
	return s.stageFile(it, fi)
}

// stageFile prepara un archivo (o solo calcula su resumen con DryRun) y
// aplica la política si el destino existe.
func (s *stager) stageFile(it *item, fi fs.FileInfo) error {
	if it.exists && it.policy == fsplan.FailIfExists {
		it.decision = dFail
		return nil
	}
	if it.exists && fi.Mode().IsRegular() && it.src != "" {
		if same, err := sameFile(it.src, it.dst); err != nil || same {
			return sameSourceErr(it, err, same)
		}
	}
	sum, err := s.produce(it, func(w io.Writer) (fsplan.Stats, error) { return transformItem(w, it) })
	if err != nil {
		return err
	}
	it.decision, err = decideFile(it, fi, sum)
	return err
}

func sameSourceErr(it *item, err error, same bool) error {
	if same {
		return fmt.Errorf("el origen y el destino son el mismo archivo: %s", it.dst)
	}
	return fmt.Errorf("no puedo comprobar %s: %w", it.dst, err)
}

// produce escribe la salida de fill en una ruta preparada (salvo DryRun) y
// devuelve su resumen.
func (s *stager) produce(it *item, fill func(io.Writer) (fsplan.Stats, error)) (*digest, error) {
	d := newDigest()
	if s.dry {
		st, err := fill(d)
		it.stats = st
		return d, wrapFill(it, err)
	}
	p, err := s.newPath(it.dst)
	if err != nil {
		return nil, err
	}
	err = writeStaged(p, it.perm, func(f io.Writer) error {
		st, err := fill(io.MultiWriter(f, d))
		it.stats = st
		return err
	})
	if err != nil {
		return nil, wrapFill(it, err)
	}
	it.staged = p
	return d, nil
}

func wrapFill(it *item, err error) error {
	if err == nil {
		return nil
	}
	return fmt.Errorf("no pude preparar %s desde %s: %w", it.dst, it.srcName(), err)
}

// srcName describe el origen de un elemento para los mensajes.
func (it *item) srcName() string {
	if it.data != nil {
		return "contenido en línea"
	}
	return it.src
}

// readSource devuelve el contenido de origen (en línea o del archivo).
func (it *item) readSource() ([]byte, error) {
	if it.data != nil {
		return it.data, nil
	}
	return os.ReadFile(it.src)
}

// decideFile aplica la política a un destino existente.
func decideFile(it *item, fi fs.FileInfo, sum *digest) (decision, error) {
	if !it.exists || it.policy == fsplan.Replace {
		return dWrite, nil
	}
	same := false
	if fi.Mode().IsRegular() {
		var err error
		if same, err = sum.matches(it.dst, fi.Size()); err != nil {
			return 0, fmt.Errorf("no puedo leer %s: %w", it.dst, err)
		}
	}
	switch {
	case same:
		return dSkip, nil
	case it.policy == fsplan.SkipIfSame:
		return dFail, nil
	}
	return dConflict, nil
}

// writeStaged crea path (0600, nunca de solo lectura mientras se escribe),
// lo llena, lo sincroniza y al final le pone perm (solo en Unix).
func writeStaged(path string, perm fs.FileMode, fill func(io.Writer) error) error {
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return err
	}
	if err := fill(f); err != nil {
		_ = f.Close()
		_ = os.Remove(path)
		return err
	}
	if err := f.Sync(); err != nil {
		_ = f.Close()
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	return setPerm(path, perm)
}

// transformItem pasa el origen de it (en línea o archivo) por su Transform.
func transformItem(w io.Writer, it *item) (fsplan.Stats, error) {
	if it.data != nil {
		return transformReader(w, bytes.NewReader(it.data), it.transform)
	}
	return transformFile(w, it.src, it.transform)
}

// transformFile pasa src por t (nil = copia) hacia w.
func transformFile(w io.Writer, src string, t fsplan.Transform) (fsplan.Stats, error) {
	in, err := os.Open(src)
	if err != nil {
		return fsplan.Stats{}, err
	}
	defer in.Close()
	return transformReader(w, in, t)
}

func transformReader(w io.Writer, in io.Reader, t fsplan.Transform) (fsplan.Stats, error) {
	if t == nil {
		_, err := io.Copy(w, in)
		return fsplan.Stats{}, err
	}
	return t(w, in)
}

// sameFile indica si a y b son el mismo archivo en disco.
func sameFile(a, b string) (bool, error) {
	fa, err := os.Stat(a)
	if err != nil {
		return false, err
	}
	fb, err := os.Stat(b)
	if err != nil {
		return false, err
	}
	return os.SameFile(fa, fb), nil
}

// digest resume lo escrito (tamaño y SHA-256) para comparar sin releer.
type digest struct {
	h hash.Hash
	n int64
}

func newDigest() *digest { return &digest{h: sha256.New()} }

func (d *digest) Write(p []byte) (int, error) {
	d.n += int64(len(p))
	return d.h.Write(p)
}

// matches compara el resumen con el contenido de path (de tamaño size).
func (d *digest) matches(path string, size int64) (bool, error) {
	if size != d.n {
		return false, nil
	}
	f, err := os.Open(path)
	if err != nil {
		return false, err
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return false, err
	}
	return bytes.Equal(h.Sum(nil), d.h.Sum(nil)), nil
}

// addStats suma o a s.
func addStats(s *fsplan.Stats, o fsplan.Stats) {
	s.Changed += o.Changed
	s.Invalid += o.Invalid
}
