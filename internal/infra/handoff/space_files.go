package handoff

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"copysse/internal/domain"
)

// EnsureDir crea workdir/rel: cada carpeta de por medio tiene que ser una
// carpeta de verdad (se crea con 0700 si falta).
func (Space) EnsureDir(workdir, rel string) (string, error) {
	if rel == "" {
		return workdir, nil
	}
	if err := domain.ValidRelPath(rel, false); err != nil {
		return "", err
	}
	cur := workdir
	for _, part := range strings.Split(rel, "/") {
		cur = filepath.Join(cur, part)
		if err := privateDir(cur); err != nil {
			return "", err
		}
	}
	return cur, nil
}

// PutFile copia src a workdir/rel con 0600: las carpetas de por medio
// tienen que ser carpetas de verdad (se crean con 0700 si faltan) y el
// archivo se crea nuevo (O_EXCL: un enlace en su sitio hace fallar).
func (Space) PutFile(workdir, rel, src string) error {
	if err := domain.ValidRelPath(rel, false); err != nil {
		return err
	}
	parts := strings.Split(rel, "/")
	cur := workdir
	for _, part := range parts[:len(parts)-1] {
		cur = filepath.Join(cur, part)
		if err := privateDir(cur); err != nil {
			return err
		}
	}
	dst := filepath.Join(cur, parts[len(parts)-1])
	if fi, err := os.Lstat(dst); err == nil && fi.Mode().IsRegular() {
		if err := os.Remove(dst); err != nil {
			return err
		}
	}
	return copyNew(src, dst)
}

func copyNew(src, dst string) (err error) {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.OpenFile(dst, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
	if err != nil {
		return fmt.Errorf("escribir %s: %w", filepath.Base(dst), err)
	}
	defer func() {
		if cerr := out.Close(); err == nil {
			err = cerr
		}
	}()
	_, err = io.Copy(out, in)
	return err
}

// decodeStrict decodifica JSON sin campos desconocidos.
func decodeStrict(data []byte, v any) error {
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	return dec.Decode(v)
}
