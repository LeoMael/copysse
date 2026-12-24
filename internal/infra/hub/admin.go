package hub

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"regexp"
	"strconv"
	"strings"

	"copysse/internal/app"
	"copysse/internal/domain"
)

var recipientRe = regexp.MustCompile(`^age1[a-z0-9]{20,100}$`)

// Spaces lista los espacios del almacén (vacío si aún no existe).
func (c Client) Spaces(ctx context.Context, s domain.Server) ([]string, error) {
	out, err := c.small(ctx, s, "spaces", nil, nil, maxSmall)
	if err != nil {
		return nil, err
	}
	var names []string
	for _, l := range strings.Split(strings.TrimSpace(string(out)), "\n") {
		if domain.ValidSpaceName(l) == nil {
			names = append(names, l)
		}
	}
	return names, nil
}

// InitSpace crea el almacén (si falta) y el espacio, con la identidad ya
// envuelta con la frase de paso. app.ErrHubExists si el espacio ya existía.
func (c Client) InitSpace(ctx context.Context, s domain.Server, info domain.SpaceInfo, wrappedKey []byte) error {
	if err := domain.ValidSpaceName(info.Name); err != nil {
		return err
	}
	if info.Kind != domain.SpacePersonal && info.Kind != domain.SpaceTeam {
		return fmt.Errorf("tipo de espacio no válido: %q", info.Kind)
	}
	if !recipientRe.MatchString(info.Recipient) || len(wrappedKey) == 0 {
		return fmt.Errorf("%w: espacio sin llave válida", app.ErrMisconfig)
	}
	args := []string{info.Name, info.Kind, info.Recipient, strconv.FormatInt(info.CreatedAt.Unix(), 10)}
	return c.call(ctx, s, "init", args, bytes.NewReader(wrappedKey), io.Discard)
}

// SpaceKey devuelve la identidad del espacio envuelta con su frase de paso.
func (c Client) SpaceKey(ctx context.Context, s domain.Server, space string) ([]byte, error) {
	if err := domain.ValidSpaceName(space); err != nil {
		return nil, err
	}
	return c.small(ctx, s, "key", []string{space}, nil, maxKey)
}

// Purge borra el almacén entero (solo si la carpeta tiene hub.json).
func (c Client) Purge(ctx context.Context, s domain.Server) error {
	return c.call(ctx, s, "purge", nil, nil, io.Discard)
}

// FixPerms quita los permisos del grupo y de otros en todo el almacén.
func (c Client) FixPerms(ctx context.Context, s domain.Server) error {
	return c.call(ctx, s, "fixperms", nil, nil, io.Discard)
}

// TakeCred escribe en w la entrega name; sin keep la aparta antes con mv.
func (c Client) TakeCred(ctx context.Context, s domain.Server, space, name string, keep bool, w io.Writer) error {
	if err := checkCred(space, name); err != nil {
		return err
	}
	flag := "0"
	if keep {
		flag = "1"
	}
	out, err := c.small(ctx, s, "take", []string{space, name, flag}, nil, maxCred)
	if err != nil {
		return err
	}
	_, err = w.Write(out)
	clear(out)
	return err
}

// ReturnCred devuelve a su sitio una entrega apartada con TakeCred.
func (c Client) ReturnCred(ctx context.Context, s domain.Server, space, name string) error {
	if err := checkCred(space, name); err != nil {
		return err
	}
	return c.call(ctx, s, "untake", []string{space, name}, nil, io.Discard)
}

func checkCred(space, name string) error {
	if err := domain.ValidStoreSpace(space); err != nil {
		return err
	}
	if !domain.ValidCredObject(name) {
		return fmt.Errorf("entrega no válida: %q", name)
	}
	return nil
}
