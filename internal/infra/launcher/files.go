package launcher

import (
	"bytes"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"

	"copysse/internal/infra/text"
)

// Marker identifica los scripts de lanzador de copysse (Unix): copysse solo
// reemplaza o quita un script que la lleve.
const Marker = "# copysse launcher"

// asidePattern son los lanzadores apartados porque estaban en uso (Windows
// no deja borrar un .exe en ejecución, pero sí renombrarlo).
const asidePattern = ".*.copysse-old-*"

// fileName es el nombre del archivo del lanzador de cmd.
func fileName(goos, cmd string) string {
	if goos == "windows" {
		return cmd + ".exe"
	}
	return cmd
}

// script es el lanzador Unix de cmd, que ejecuta target.
func script(target, cmd string) []byte {
	return []byte("#!/bin/sh\n" + Marker + ": lo genera copysse (copysse shell-init); no lo edites.\n" +
		"exec " + text.QuoteShAlways(target) + " launch " + text.QuoteShAlways(cmd) + " -- \"$@\"\n")
}

// hasMarker dice si path es un script con la marca de copysse (lee como
// mucho 4 KiB; un enlace simbólico nunca es nuestro).
func hasMarker(path string) bool {
	fi, err := os.Lstat(path)
	if err != nil || !fi.Mode().IsRegular() {
		return false
	}
	f, err := os.Open(path)
	if err != nil {
		return false
	}
	defer f.Close()
	buf := make([]byte, 4096)
	n, _ := io.ReadFull(f, buf)
	return bytes.HasPrefix(buf[:n], []byte("#!/bin/sh\n"+Marker))
}

// sameFile dice si a y b son el mismo archivo (mismo inodo: enlace duro).
func sameFile(a, b string) bool {
	fa, err := os.Stat(a)
	if err != nil {
		return false
	}
	fb, err := os.Stat(b)
	return err == nil && os.SameFile(fa, fb)
}

// fileSHA256 es el sha256 del archivo en hexadecimal ("" si no se puede leer).
func fileSHA256(path string) string {
	f, err := os.Open(path)
	if err != nil {
		return ""
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return ""
	}
	return hex.EncodeToString(h.Sum(nil))
}

// sameContent dice si a y b tienen el mismo contenido (copia del ejecutable).
func sameContent(a, b string) bool {
	fa, err := os.Stat(a)
	if err != nil {
		return false
	}
	fb, err := os.Stat(b)
	if err != nil || fa.Size() != fb.Size() {
		return false
	}
	ha := fileSHA256(a)
	return ha != "" && ha == fileSHA256(b)
}

// writeScript escribe el script de forma atómica con permisos 0755.
func writeScript(path string, data []byte) error {
	tmp, err := tempBeside(path)
	if err != nil {
		return err
	}
	if err := os.WriteFile(tmp, data, 0o755); err != nil {
		os.Remove(tmp)
		return err
	}
	if err := os.Chmod(tmp, 0o755); err != nil {
		os.Remove(tmp)
		return err
	}
	return place(tmp, path)
}

// linkOrCopy deja en path un enlace duro a target o, si no se puede (otra
// unidad, sistema de archivos sin enlaces), una copia. copied dice cuál.
func linkOrCopy(target, path string) (copied bool, err error) {
	tmp, err := tempBeside(path)
	if err != nil {
		return false, err
	}
	if err := os.Link(target, tmp); err != nil {
		if err := copyFile(target, tmp); err != nil {
			os.Remove(tmp)
			return false, err
		}
		copied = true
	}
	return copied, place(tmp, path)
}

// tempBeside reserva un nombre libre junto a path (el archivo no existe).
func tempBeside(path string) (string, error) { return besideName(path, "tmp") }

// besideName es .<base>.copysse-<kind>-<aleatorio> en la carpeta de path.
func besideName(path, kind string) (string, error) {
	var b [6]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", err
	}
	name := "." + filepath.Base(path) + ".copysse-" + kind + "-" + hex.EncodeToString(b[:])
	return filepath.Join(filepath.Dir(path), name), nil
}

func copyFile(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.OpenFile(dst, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o755)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		out.Close()
		return err
	}
	if err := out.Sync(); err != nil {
		out.Close()
		return err
	}
	return out.Close()
}

// place mueve tmp a path. Si path no se puede reemplazar (en Windows, un
// .exe en uso), lo aparta antes con otro nombre.
func place(tmp, path string) error {
	if err := os.Rename(tmp, path); err == nil {
		return nil
	}
	if err := removeFile(path); err != nil {
		os.Remove(tmp)
		return err
	}
	if err := os.Rename(tmp, path); err != nil {
		os.Remove(tmp)
		return fmt.Errorf("no pude escribir %s: %w", path, err)
	}
	return nil
}

// removeFile borra path; si está en uso lo aparta (se borra en otra pasada).
func removeFile(path string) error {
	err := os.Remove(path)
	if err == nil || errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	aside, terr := besideName(path, "old")
	if terr != nil {
		return err
	}
	if rerr := os.Rename(path, aside); rerr != nil {
		return fmt.Errorf("no pude quitar %s: %w", path, err)
	}
	_ = os.Remove(aside)
	return nil
}

// cleanAside borra los lanzadores apartados que ya no están en uso.
func cleanAside(dir string) {
	old, _ := filepath.Glob(filepath.Join(dir, asidePattern))
	for _, p := range old {
		_ = os.Remove(p)
	}
}
