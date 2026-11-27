package gitsnap

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"copysse/internal/infra/sys"
)

// Archivos de git lfs en la foto. Sin el filtro, `git add` lee el archivo
// entero, no su puntero: viajaría fuera de LFS y volvería así en la rama de
// vuelta. Por eso un archivo de lfs que no cambió (el mismo oid y tamaño
// que dice el puntero de HEAD) lleva ese puntero, y la carpeta de trabajo
// del servidor tiene los punteros (sin el contenido: allí no hay de dónde
// bajarlo). Uno cambiado o nuevo hace fallar la foto de ida: habría que
// subirlo a LFS antes (haciendo commit con git lfs). Sin el smudge (sin
// git-lfs o con GIT_LFS_SKIP_SMUDGE), el archivo es el propio puntero de
// HEAD, y eso tampoco es un cambio (auditoría B-2). Para L, el respaldo
// local de antes de volver, se deja como esté.

// maxPointer es el tamaño máximo de un puntero de lfs (la especificación
// pide menos de 1024 bytes).
const maxPointer = 1024

// lfsPointer es un puntero de lfs de HEAD: su entrada en el árbol y lo que
// dice del contenido.
type lfsPointer struct {
	mode, blob string
	oid        string // sha256 del contenido
	size       int64
	text       string // el puntero tal cual (el blob de HEAD)
}

// keepPointers pone en el índice temporal (env) el puntero de HEAD de cada
// archivo de lfs que no cambió. Con strict, uno cambiado o nuevo es un error.
func (r repo) keepPointers(env, lfs []string, strict bool) error {
	if len(lfs) == 0 {
		return nil
	}
	ptrs, err := r.headPointers(lfs)
	if err != nil {
		return err
	}
	var info strings.Builder
	var changed []string
	for _, p := range lfs {
		ptr, inHead := ptrs[p]
		switch same, exists := sameContent(filepath.Join(r.git.Dir(), filepath.FromSlash(p)), ptr); {
		case same:
			fmt.Fprintf(&info, "%s %s\t%s\x00", ptr.mode, ptr.blob, p)
		case exists && (!inHead || ptr.oid != ""):
			changed = append(changed, p) // nuevo, o distinto de su puntero
		}
	}
	if strict && len(changed) > 0 {
		return refuse("hay archivos de git lfs nuevos o cambiados sin subir: %s. Viajarían enteros, fuera de LFS: haz "+
			"commit de ellos con git lfs antes de pasar el trabajo", listSome(changed))
	}
	if info.Len() == 0 {
		return nil
	}
	_, err = r.run(sys.GitCmd{Args: []string{"update-index", "-z", "--index-info"}, Env: env,
		Stdin: strings.NewReader(info.String())})
	return err
}

// headPointers son las entradas de HEAD de las rutas paths, con lo que dice
// su puntero de lfs (oid vacío: en HEAD está el archivo entero).
func (r repo) headPointers(paths []string) (map[string]lfsPointer, error) {
	out := map[string]lfsPointer{}
	if !r.hasHead() {
		return out, nil
	}
	tree, err := r.raw(sys.GitCmd{Args: []string{"ls-tree", "-r", "-z", "-l", "HEAD"}, Timeout: timeoutBig})
	if err != nil {
		return nil, err
	}
	want, small := map[string]bool{}, map[string]lfsPointer{}
	for _, p := range paths {
		want[p] = true
	}
	for _, e := range strings.Split(tree, "\x00") {
		p, ptr, size, ok := treeBlob(e)
		if !ok || !want[p] {
			continue
		}
		out[p] = ptr
		if size < maxPointer {
			small[p] = ptr
		}
	}
	if err := r.readPointers(small); err != nil {
		return nil, err
	}
	for p, ptr := range small {
		out[p] = ptr
	}
	return out, nil
}

// treeBlob lee una entrada de `ls-tree -z -l`: «<modo> blob <sha> <tamaño>»
// TAB «<ruta>» (ok false si no es un blob).
func treeBlob(e string) (string, lfsPointer, int, bool) {
	meta, p, ok := strings.Cut(e, "\t")
	f := strings.Fields(meta)
	if !ok || len(f) != 4 || f[1] != "blob" {
		return "", lfsPointer{}, 0, false
	}
	size, err := strconv.Atoi(f[3])
	return p, lfsPointer{mode: f[0], blob: f[2]}, size, err == nil
}

// readPointers lee los blobs de ptrs con una sola llamada (cat-file
// --batch) y apunta lo que dice cada puntero de lfs (los que no lo son se
// quedan sin oid).
func (r repo) readPointers(ptrs map[string]lfsPointer) error {
	if len(ptrs) == 0 {
		return nil
	}
	var in strings.Builder
	order := make([]string, 0, len(ptrs))
	for p, ptr := range ptrs {
		order = append(order, p)
		in.WriteString(ptr.blob + "\n")
	}
	out, err := r.raw(sys.GitCmd{Args: []string{"cat-file", "--batch"}, Stdin: strings.NewReader(in.String())})
	if err != nil {
		return err
	}
	br := bufio.NewReader(strings.NewReader(out))
	for _, p := range order {
		body, err := batchBlob(br)
		if err != nil {
			return fmt.Errorf("leer los punteros de git lfs: %w", err)
		}
		ptr := ptrs[p]
		if oid, size, ok := parsePointer(body); ok {
			ptr.oid, ptr.size, ptr.text = oid, size, body
			ptrs[p] = ptr
		}
	}
	return nil
}

// batchBlob lee una respuesta de `cat-file --batch`: «<sha> blob <tamaño>»,
// el contenido y un salto de línea.
func batchBlob(br *bufio.Reader) (string, error) {
	head, err := br.ReadString('\n')
	if err != nil {
		return "", err
	}
	f := strings.Fields(head)
	if len(f) != 3 || f[1] != "blob" {
		return "", fmt.Errorf("respuesta inesperada: %q", strings.TrimSpace(head))
	}
	n, err := strconv.Atoi(f[2])
	if err != nil || n > maxPointer {
		return "", fmt.Errorf("tamaño inesperado: %q", f[2])
	}
	body := make([]byte, n+1)
	if _, err := io.ReadFull(br, body); err != nil {
		return "", err
	}
	return string(body[:n]), nil
}

// parsePointer lee un puntero de lfs: «version https://git-lfs.github.com/
// spec/v1», «oid sha256:<hex>» y «size <n>».
func parsePointer(s string) (oid string, size int64, ok bool) {
	lines := strings.Split(strings.TrimRight(s, "\n"), "\n")
	if len(lines) < 3 || !strings.HasPrefix(lines[0], "version https://git-lfs.github.com/spec/") {
		return "", 0, false
	}
	for _, l := range lines[1:] {
		if v, found := strings.CutPrefix(l, "oid sha256:"); found {
			oid = v
		} else if v, found := strings.CutPrefix(l, "size "); found {
			size, _ = strconv.ParseInt(v, 10, 64)
		}
	}
	return oid, size, len(oid) == 64 && size >= 0
}

// sameContent dice si el archivo p es el contenido del puntero ptr (mismo
// tamaño y sha256) o el propio puntero (sin smudge), y si existe como
// archivo normal.
func sameContent(p string, ptr lfsPointer) (same, exists bool) {
	fi, err := os.Lstat(p)
	if err != nil || !fi.Mode().IsRegular() {
		return false, err == nil
	}
	if ptr.oid == "" {
		return false, true
	}
	if fi.Size() == ptr.size {
		if sum, err := fileSHA(p); err == nil && sum == ptr.oid {
			return true, true
		}
	}
	if fi.Size() == int64(len(ptr.text)) {
		data, err := os.ReadFile(p)
		return err == nil && string(data) == ptr.text, true
	}
	return false, true
}
