package extkit

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"path"
	"sort"
	"strings"

	"copysse/internal/domain"
)

// ephemeralNames son carpetas y archivos que no forman parte de una
// extensión (basura del sistema, control de versiones, marcas de uso).
var ephemeralNames = map[string]bool{".DS_Store": true, ".git": true, ".in_use": true}

// IsEphemeral indica si la ruta relativa rel (con '/') no cuenta como
// contenido: algún segmento es .DS_Store, .git o .in_use, o el último acaba
// en .tmp.
func IsEphemeral(rel string) bool {
	segs := strings.Split(rel, "/")
	for _, s := range segs {
		if ephemeralNames[s] {
			return true
		}
	}
	return strings.HasSuffix(segs[len(segs)-1], ".tmp")
}

// IsTrivialEphemeral indica si lo efímero de rel es solo basura que nadie
// espera en una extensión y de la que no merece la pena avisar: .DS_Store (el
// Finder de macOS) o .git (control de versiones). Los demás (*.tmp, .in_use)
// pueden ser trabajo a medias y se avisan.
func IsTrivialEphemeral(rel string) bool {
	for _, s := range strings.Split(rel, "/") {
		if s == ".DS_Store" || s == ".git" {
			return true
		}
	}
	return false
}

// HashTree calcula el hash (sha256 en hexadecimal) de un árbol: rutas
// relativas ordenadas, bytes y bit de ejecución. No depende del orden de
// files ni de los archivos efímeros (IsEphemeral). Las rutas se comparan con
// '/' como separador.
func HashTree(files []domain.PayloadFile) string {
	kept := make([]domain.PayloadFile, 0, len(files))
	for _, f := range files {
		f.Path = path.Clean(strings.ReplaceAll(f.Path, "\\", "/"))
		if !IsEphemeral(f.Path) {
			kept = append(kept, f)
		}
	}
	sort.Slice(kept, func(i, j int) bool { return kept[i].Path < kept[j].Path })
	h := sha256.New()
	for _, f := range kept {
		writeEntry(h, f)
	}
	return hex.EncodeToString(h.Sum(nil))
}

// writeEntry escribe una entrada con longitudes por delante, para que dos
// árboles distintos no puedan dar la misma secuencia de bytes.
func writeEntry(h interface{ Write([]byte) (int, error) }, f domain.PayloadFile) {
	var n [8]byte
	binary.BigEndian.PutUint64(n[:], uint64(len(f.Path)))
	_, _ = h.Write(n[:])
	_, _ = h.Write([]byte(f.Path))
	exec := byte(0)
	if f.Executable() {
		exec = 1
	}
	_, _ = h.Write([]byte{exec})
	binary.BigEndian.PutUint64(n[:], uint64(len(f.Data)))
	_, _ = h.Write(n[:])
	_, _ = h.Write(f.Data)
}

// TreeSize son los bytes del contenido de un árbol.
func TreeSize(files []domain.PayloadFile) int64 {
	var n int64
	for _, f := range files {
		n += int64(len(f.Data))
	}
	return n
}
