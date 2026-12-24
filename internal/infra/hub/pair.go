package hub

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"strconv"
	"strings"
	"time"

	"copysse/internal/app"
	"copysse/internal/domain"
)

var _ app.HubPairs = Client{}

// PutPair deja la llave envuelta de un workspace esperando a otro equipo (`hub
// pairput`), en lugar de la que hubiera. La caducidad la pone el reloj del
// servidor, que es el que la borra.
func (c Client) PutPair(ctx context.Context, s domain.Server, space string, wrapped []byte, ttl time.Duration) (time.Time, error) {
	if err := pairSpace(s, space); err != nil {
		return time.Time{}, err
	}
	sum := sha256.Sum256(wrapped)
	args := []string{space, hex.EncodeToString(sum[:]), strconv.Itoa(int(ttl / time.Second))}
	out, err := c.small(ctx, s, "pairput", args, bytes.NewReader(wrapped), maxSmall)
	if err != nil {
		return time.Time{}, err
	}
	at, err := strconv.ParseInt(strings.TrimSpace(string(out)), 10, 64)
	if err != nil || at <= 0 {
		return time.Time{}, fmt.Errorf("%w: el servidor no dijo cuándo caduca el código", app.ErrIntegrity)
	}
	return time.Unix(at, 0).UTC(), nil
}

// TakePair se lleva la que espera, apartándola con mv: solo un equipo puede
// (app.ErrPairGone si no hay ninguna).
func (c Client) TakePair(ctx context.Context, s domain.Server, space string) (string, []byte, error) {
	if err := pairSpace(s, space); err != nil {
		return "", nil, err
	}
	out, err := c.small(ctx, s, "pairtake", []string{space}, nil, maxCred)
	if err != nil {
		return "", nil, err
	}
	head, data, _ := bytes.Cut(out, []byte("\n"))
	name, sum := string(head), sha256.Sum256(data)
	if !domain.ValidCredObject(name) || !strings.HasSuffix(name, "-"+hex.EncodeToString(sum[:])+".age") {
		return "", nil, fmt.Errorf("%w: la llave que esperaba en el servidor está dañada", app.ErrIntegrity)
	}
	return name, data, nil
}

// ReturnPair deshace TakePair (el código no la abría).
func (c Client) ReturnPair(ctx context.Context, s domain.Server, space, name string) error {
	if err := pairSpace(s, space); err != nil {
		return err
	}
	if !domain.ValidCredObject(name) {
		return fmt.Errorf("%w: nombre no válido", app.ErrMisconfig)
	}
	return c.call(ctx, s, "pairback", []string{space, name}, nil, io.Discard)
}

func pairSpace(s domain.Server, space string) error {
	if s.Team != "" {
		return fmt.Errorf("%w: el servidor de un grupo no tiene workspaces", app.ErrUsage)
	}
	return domain.ValidWorkspaceName(space)
}
