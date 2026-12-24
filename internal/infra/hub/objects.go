package hub

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"

	"copysse/internal/app"
)

// Objects prepara y abre objetos del almacén en carpetas locales privadas
// (app.ObjectFiles). Cifrar y descifrar es cosa de Cipher (infra/secret).
type Objects struct {
	Cipher app.SpaceCipher
	// Pass cifra solo con una frase (lo suelto).
	Pass app.PassFiles
}

var _ app.ObjectFiles = Objects{}

// SealFile cifra src para recipient en dir/<sha256>.age.
func (o Objects) SealFile(recipient, src, dir string) (string, int64, error) {
	in, err := os.Open(src)
	if err != nil {
		return "", 0, err
	}
	defer in.Close()
	name, path, err := o.seal(recipient, in, dir, "")
	if err != nil {
		return "", 0, err
	}
	fi, err := os.Stat(path)
	if err != nil {
		return "", 0, err
	}
	return name[:len(name)-len(".age")], fi.Size(), nil
}

// SealBytes cifra plain en dir/<prefix><sha256>.age y devuelve nombre y ruta.
func (o Objects) SealBytes(recipient string, plain []byte, dir, prefix string) (string, string, error) {
	return o.seal(recipient, bytes.NewReader(plain), dir, prefix)
}

func (o Objects) seal(recipient string, src io.Reader, dir, prefix string) (string, string, error) {
	if o.Cipher == nil {
		return "", "", app.ErrMisconfig
	}
	return store(dir, prefix, ".age", func(w io.Writer) error { return o.Cipher.Seal(recipient, src, w) })
}

// StoreFile copia src tal cual en dir/<sha256>.copysse (un sitio sin cifrar).
func (Objects) StoreFile(src, dir string) (string, int64, error) {
	in, err := os.Open(src)
	if err != nil {
		return "", 0, err
	}
	defer in.Close()
	var size int64
	name, _, err := store(dir, "", app.BundleExt, func(w io.Writer) (err error) {
		size, err = io.Copy(w, in)
		return err
	})
	return strings.TrimSuffix(name, app.BundleExt), size, err
}

// StoreBytes deja data, que ya viene cifrada, en dir/<prefix><sha256>.age.
func (Objects) StoreBytes(data []byte, dir, prefix string) (string, string, error) {
	return store(dir, prefix, ".age", func(w io.Writer) error {
		_, err := w.Write(data)
		return err
	})
}

// store escribe un archivo nuevo de dir que se llama como el sha256 de lo que
// escribe write.
func store(dir, prefix, ext string, write func(io.Writer) error) (string, string, error) {
	tmp, err := os.CreateTemp(dir, ".seal-*")
	if err != nil {
		return "", "", err
	}
	defer os.Remove(tmp.Name())
	h := sha256.New()
	err = write(io.MultiWriter(tmp, h))
	if cerr := tmp.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		return "", "", err
	}
	name := prefix + hex.EncodeToString(h.Sum(nil)) + ext
	path := filepath.Join(dir, name)
	if err := os.Rename(tmp.Name(), path); err != nil {
		return "", "", err
	}
	return name, path, nil
}

// OpenFile descifra src con identity en dst (0600; nunca pisa). Si falla,
// dst no queda.
func (o Objects) OpenFile(identity, src, dst string) error {
	if o.Cipher == nil {
		return app.ErrMisconfig
	}
	return open(src, dst, func(in io.Reader, out io.Writer) error { return o.Cipher.Open(identity, in, out) })
}

// SealFilePass cifra src solo con la frase en dir/<sha256>.age.
func (o Objects) SealFilePass(pass, src, dir string) (string, int64, error) {
	if o.Pass == nil {
		return "", 0, app.ErrMisconfig
	}
	in, err := os.Open(src)
	if err != nil {
		return "", 0, err
	}
	defer in.Close()
	name, path, err := store(dir, "", ".age", func(w io.Writer) error { return o.Pass.SealWithPass(in, w, pass) })
	if err != nil {
		return "", 0, err
	}
	fi, err := os.Stat(path)
	if err != nil {
		return "", 0, err
	}
	return strings.TrimSuffix(name, ".age"), fi.Size(), nil
}

// OpenFilePass es OpenFile con una frase.
func (o Objects) OpenFilePass(pass, src, dst string) error {
	if o.Pass == nil {
		return app.ErrMisconfig
	}
	return open(src, dst, func(in io.Reader, out io.Writer) error { return o.Pass.OpenWithPass(in, out, pass) })
}

// open escribe en dst (0600; nunca pisa) lo que read saca de src. Si falla, dst
// no queda.
func open(src, dst string, read func(io.Reader, io.Writer) error) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.OpenFile(dst, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return err
	}
	err = read(in, out)
	if cerr := out.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		return errors.Join(err, os.Remove(dst))
	}
	return nil
}
