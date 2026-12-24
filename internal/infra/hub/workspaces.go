package hub

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"strconv"
	"strings"
	"time"

	"copysse/internal/app"
	"copysse/internal/domain"
)

// Workspaces son los workspaces del servidor personal, sin abrirlos, y lo
// suelto (`hub wsls`). El espacio de las skills de «personal» no sale: cuenta
// en «personal».
func (c Client) Workspaces(ctx context.Context, s domain.Server) ([]domain.WorkspaceInfo, *domain.LooseInfo, error) {
	if s.Team != "" {
		return nil, nil, fmt.Errorf("%w: el servidor de un grupo no tiene workspaces", app.ErrUsage)
	}
	out, err := c.small(ctx, s, "wsls", nil, nil, maxSmall)
	if err != nil {
		return nil, nil, err
	}
	return parseWorkspaces(string(out))
}

func parseWorkspaces(out string) ([]domain.WorkspaceInfo, *domain.LooseInfo, error) {
	var list []domain.WorkspaceInfo
	var loose *domain.LooseInfo
	var skills *domain.WorkspaceInfo
	for _, line := range strings.Split(strings.TrimSpace(out), "\n") {
		f := strings.Fields(line)
		switch {
		case len(f) == 0:
			continue
		case f[0] == "loose" && len(f) == 5:
			n, err := numbers(f[1:])
			if err != nil {
				return nil, nil, err
			}
			loose = &domain.LooseInfo{Rev: int(n[0]), Objects: int(n[1]), Size: n[2] << 10, Creds: int(n[3])}
			continue
		}
		w, err := parseWorkspace(f)
		if err != nil {
			return nil, nil, err
		}
		switch {
		case w.Name == domain.ExtSpace:
			skills = w
		case w.Kind != domain.SpaceTeam:
			list = append(list, *w)
		}
	}
	for i := range list {
		if list[i].Name == domain.PersonalSpace && skills != nil {
			list[i].Objects += skills.Objects
			list[i].Size += skills.Size
		}
	}
	return list, loose, nil
}

// parseWorkspace lee «ws NOMBRE TIPO CIFRADO CREADO REV OBJETOS KIB ENTREGAS».
func parseWorkspace(f []string) (*domain.WorkspaceInfo, error) {
	if len(f) != 9 || f[0] != "ws" || domain.ValidSpaceName(f[1]) != nil || (f[3] != "0" && f[3] != "1") {
		return nil, badList()
	}
	n, err := numbers(f[4:])
	if err != nil {
		return nil, err
	}
	w := &domain.WorkspaceInfo{Name: f[1], Kind: f[2], Encrypted: f[3] == "1", Rev: int(n[1]), Objects: int(n[2]),
		Size: n[3] << 10, Creds: int(n[4])}
	if n[0] > 0 {
		w.CreatedAt = time.Unix(n[0], 0).UTC()
	}
	return w, nil
}

func numbers(fs []string) ([]int64, error) {
	out := make([]int64, 0, len(fs))
	for _, f := range fs {
		n, err := strconv.ParseInt(f, 10, 64)
		if err != nil || n < 0 || n > 1<<50 {
			return nil, badList()
		}
		out = append(out, n)
	}
	return out, nil
}

func badList() error {
	return fmt.Errorf("%w: la lista de workspaces del servidor no se entiende", app.ErrIntegrity)
}

// NewWorkspace crea un workspace (`hub wsnew`).
func (c Client) NewWorkspace(ctx context.Context, s domain.Server, w domain.WorkspaceInfo, recipient string, wrappedKey []byte) error {
	if err := domain.ValidWorkspaceName(w.Name); err != nil {
		return err
	}
	enc := "0"
	switch {
	case s.Team != "":
		return fmt.Errorf("%w: el servidor de un grupo no tiene workspaces", app.ErrUsage)
	case w.Encrypted && (!recipientRe.MatchString(recipient) || len(wrappedKey) == 0):
		return fmt.Errorf("%w: workspace sin llave válida", app.ErrMisconfig)
	case w.Encrypted:
		enc = "1"
	case recipient != "" || len(wrappedKey) > 0:
		return fmt.Errorf("%w: un workspace sin cifrar no lleva llave", app.ErrMisconfig)
	default:
		recipient = "-"
	}
	args := []string{w.Name, enc, recipient, strconv.FormatInt(w.CreatedAt.Unix(), 10)}
	return c.call(ctx, s, "wsnew", args, bytes.NewReader(wrappedKey), io.Discard)
}

// RemoveWorkspace borra un workspace entero (`hub wsrm`).
func (c Client) RemoveWorkspace(ctx context.Context, s domain.Server, name string) error {
	if err := domain.ValidWorkspaceName(name); err != nil {
		return err
	}
	if s.Team != "" {
		return fmt.Errorf("%w: el servidor de un grupo no tiene workspaces", app.ErrUsage)
	}
	return c.call(ctx, s, "wsrm", []string{name}, nil, io.Discard)
}
