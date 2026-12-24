package remote

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"copysse/internal/app"
	"copysse/internal/domain"
)

// keyHead es cuánto se lee, como mucho, de una llave privada: su cabecera.
const keyHead = 64

// maxKeyFiles limita los archivos de ~/.ssh que se miran.
const maxKeyFiles = 500

var privHeadRe = regexp.MustCompile(`^-----BEGIN (?:(?:OPENSSH|RSA|EC|DSA|ENCRYPTED) )?PRIVATE KEY-----`)

var _ app.SSHKeyLister = Keys{}

// ListKeys lista las llaves privadas de la carpeta (sin bajar a subcarpetas
// ni seguir enlaces): los archivos con una .pub válida al lado o con la
// cabecera de una llave privada. La dedicada va primero.
func (k Keys) ListKeys(ctx context.Context) (string, []domain.LocalKey, error) {
	dir, err := k.dir()
	if err != nil {
		return "", nil, err
	}
	entries, err := os.ReadDir(dir)
	if errors.Is(err, fs.ErrNotExist) {
		return dir, nil, nil
	}
	if err != nil {
		return "", nil, err
	}
	var out []domain.LocalKey
	for i, e := range entries {
		if err := ctx.Err(); err != nil {
			return "", nil, err
		}
		if i >= maxKeyFiles || !e.Type().IsRegular() || strings.HasSuffix(e.Name(), ".pub") {
			continue
		}
		if key, ok := localKey(filepath.Join(dir, e.Name())); ok {
			out = append(out, key)
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Dedicated && !out[j].Dedicated })
	return dir, out, nil
}

func localKey(path string) (domain.LocalKey, bool) {
	key := domain.LocalKey{Path: path, Name: filepath.Base(path), Dedicated: filepath.Base(path) == DedicatedKey}
	if pub, err := readKey(path); err == nil {
		key.Type, key.Fingerprint = pubFingerprint(pub.Public)
		return key, true
	}
	return key, hasPrivateHead(path)
}

// pubFingerprint es el tipo y la huella (como ssh-keygen -l) de una pública.
func pubFingerprint(public string) (typ, print string) {
	typ, rest, _ := strings.Cut(public, " ")
	blob, _, _ := strings.Cut(rest, " ")
	raw, err := base64.StdEncoding.DecodeString(blob)
	if err != nil {
		return typ, ""
	}
	sum := sha256.Sum256(raw)
	return typ, "SHA256:" + base64.RawStdEncoding.EncodeToString(sum[:])
}

func hasPrivateHead(path string) bool {
	f, err := os.Open(path)
	if err != nil {
		return false
	}
	defer f.Close()
	head := make([]byte, keyHead)
	n, err := io.ReadFull(f, head)
	if err != nil && !errors.Is(err, io.ErrUnexpectedEOF) {
		return false
	}
	return privHeadRe.Match(head[:n])
}
