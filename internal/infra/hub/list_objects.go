package hub

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"

	"copysse/internal/app"
	"copysse/internal/domain"
)

// maxObjectList es lo más que se acepta de `hub objects` (unas 170 000
// líneas «<sha> <tamaño> <fecha>»).
const maxObjectList = 16 << 20

// ListObjects son los objetos del espacio con su tamaño y la fecha de su
// subida (`hub objects`), los nombre el índice o no. Una línea que no tiene
// la forma esperada es un error de integridad.
func (c Client) ListObjects(ctx context.Context, s domain.Server, space string) ([]app.HubObjectInfo, error) {
	if err := domain.ValidStoreSpace(space); err != nil {
		return nil, err
	}
	out, err := c.small(ctx, s, "objects", []string{space}, nil, maxObjectList)
	if err != nil {
		return nil, err
	}
	return parseObjects(string(out))
}

func parseObjects(out string) ([]app.HubObjectInfo, error) {
	var list []app.HubObjectInfo
	for _, line := range strings.Split(strings.TrimSuffix(out, "\n"), "\n") {
		if line == "" {
			continue
		}
		f := strings.Fields(line)
		var sha string
		plain := false
		if len(f) == 3 {
			sha, plain = strings.CutSuffix(f[0], ".copysse")
		}
		if !domain.ValidObject(sha) {
			return nil, fmt.Errorf("%w: la lista de objetos del servidor no se entiende", app.ErrIntegrity)
		}
		size, err1 := strconv.ParseInt(f[1], 10, 64)
		at, err2 := strconv.ParseInt(f[2], 10, 64)
		if err1 != nil || err2 != nil || size < 0 || at < 0 {
			return nil, fmt.Errorf("%w: la lista de objetos del servidor no se entiende", app.ErrIntegrity)
		}
		o := app.HubObjectInfo{Name: sha, Plain: plain, Size: size}
		if at > 0 {
			o.Uploaded = time.Unix(at, 0).UTC()
		}
		list = append(list, o)
	}
	return list, nil
}
