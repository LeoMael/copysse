package hub

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"strconv"
	"strings"

	"copysse/internal/app"
	"copysse/internal/domain"
)

// Head devuelve HEAD y el índice cifrado al que apunta, comprobado contra
// el sha256 de HEAD antes de devolverlo (nadie descifra algo sin verificar).
func (c Client) Head(ctx context.Context, s domain.Server, space string) (domain.HubHead, []byte, error) {
	if err := domain.ValidSpaceName(space); err != nil {
		return domain.HubHead{}, nil, err
	}
	out, err := c.small(ctx, s, "head", []string{space}, nil, maxIndex)
	if err != nil {
		return domain.HubHead{}, nil, err
	}
	return parseHead(out)
}

func parseHead(out []byte) (domain.HubHead, []byte, error) {
	line, rest, ok := bytes.Cut(out, []byte("\n"))
	if !ok {
		return domain.HubHead{}, nil, fmt.Errorf("%w: respuesta de HEAD incompleta", app.ErrIntegrity)
	}
	revText, sha, _ := strings.Cut(string(line), " ")
	rev, err := strconv.Atoi(revText)
	if err != nil || rev < 0 {
		return domain.HubHead{}, nil, fmt.Errorf("%w: HEAD no tiene una revisión válida", app.ErrIntegrity)
	}
	if rev == 0 {
		return domain.HubHead{}, nil, nil
	}
	if !domain.ValidObject(sha) {
		return domain.HubHead{}, nil, fmt.Errorf("%w: HEAD no tiene un sha256 válido", app.ErrIntegrity)
	}
	if got := sum(rest); got != sha {
		return domain.HubHead{}, nil, fmt.Errorf("%w: el índice %d no coincide con su sha256", app.ErrIntegrity, rev)
	}
	return domain.HubHead{Rev: rev, SHA: sha}, rest, nil
}

func sum(b []byte) string {
	h := sha256.Sum256(b)
	return hex.EncodeToString(h[:])
}

// Fetch descarga los objetos a dir/<objeto>.age en una sola llamada ssh.
// Cada uno se escribe en un temporal, se comprueba su sha256 y solo
// entonces pasa a su nombre: un objeto cambiado en el servidor nunca llega
// a descifrarse.
func (c Client) Fetch(ctx context.Context, s domain.Server, space string, objs []string, dir string) error {
	if err := domain.ValidSpaceName(space); err != nil {
		return err
	}
	if len(objs) == 0 {
		return nil
	}
	want := map[string]bool{}
	for _, o := range objs {
		if !domain.ValidObject(o) {
			return fmt.Errorf("objeto no válido: %q", o)
		}
		want[o] = true
	}
	fw := &frameWriter{dir: dir, want: want}
	err := c.call(ctx, s, "fetch", append([]string{space}, objs...), nil, fw)
	if cerr := fw.close(); err == nil {
		err = cerr
	}
	if err != nil {
		return err
	}
	if len(fw.done) != len(want) {
		return fmt.Errorf("%w: el servidor no envió todos los objetos", app.ErrIntegrity)
	}
	return nil
}
