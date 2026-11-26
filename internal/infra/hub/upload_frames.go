package hub

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"

	"copysse/internal/app"
)

// frameHeader es el tamaño fijo de la cabecera de cada pieza de una subida
// a un grupo (FRAME en hub.sh): «F NOMBRE TAMAÑO» o «E», rellena con
// espacios y acabada en un salto de línea. Con un tamaño fijo, el servidor
// lee cada cabecera con head -c y nunca una línea sin límite.
const frameHeader = 100

// writeCommitFrames escribe la confirmación en piezas: los objetos, el
// índice, la lista de lo que sobra y la marca de fin. Es el formato de los
// grupos, donde el servidor no confía en quien sube y no extrae ningún tar
// (un tar puede traer enlaces que lleven fuera del almacén).
func writeCommitFrames(w io.Writer, cm app.HubCommit) error {
	for _, u := range cm.Objects {
		if err := frameFile(w, "objects/"+u.Name, u.Path); err != nil {
			return err
		}
	}
	drop := strings.Join(cm.Drop, "\n")
	if drop != "" {
		drop += "\n"
	}
	for _, p := range []struct {
		name string
		data []byte
	}{{"index.age", cm.Index}, {"drop", []byte(drop)}} {
		if err := frameBytes(w, p.name, p.data); err != nil {
			return err
		}
	}
	_, err := w.Write(frameHead("E"))
	return err
}

// frameHead es una cabecera de pieza.
func frameHead(fields ...string) []byte {
	h := strings.Join(fields, " ")
	return []byte(h + strings.Repeat(" ", frameHeader-1-len(h)) + "\n")
}

func frameFile(w io.Writer, name, path string) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()
	fi, err := f.Stat()
	if err != nil {
		return err
	}
	if _, err := w.Write(frameHead("F", name, strconv.FormatInt(fi.Size(), 10))); err != nil {
		return err
	}
	if _, err := io.CopyN(w, f, fi.Size()); err != nil {
		return fmt.Errorf("subir %s: %w", name, err)
	}
	return nil
}

func frameBytes(w io.Writer, name string, b []byte) error {
	if _, err := w.Write(frameHead("F", name, strconv.Itoa(len(b)))); err != nil {
		return err
	}
	_, err := io.Copy(w, bytes.NewReader(b))
	return err
}
