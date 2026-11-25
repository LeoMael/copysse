package hub

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"os"
	"path/filepath"

	"copysse/internal/app"
)

// Objects prepara y abre objetos del almacén en carpetas locales privadas
// (app.ObjectFiles). Cifrar y descifrar es cosa de Cipher (infra/secret).
type Objects struct {
	Cipher app.SpaceCipher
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
	tmp, err := os.CreateTemp(dir, ".seal-*")
	if err != nil {
		return "", "", err
	}
	defer os.Remove(tmp.Name())
	h := sha256.New()
	err = o.Cipher.Seal(recipient, src, io.MultiWriter(tmp, h))
	if cerr := tmp.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		return "", "", err
	}
	name := prefix + hex.EncodeToString(h.Sum(nil)) + ".age"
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
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.OpenFile(dst, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return err
	}
	err = o.Cipher.Open(identity, in, out)
	if cerr := out.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		return errors.Join(err, os.Remove(dst))
	}
	return nil
}
