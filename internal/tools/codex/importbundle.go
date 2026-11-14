package codex

import (
	"errors"
	"fmt"
	"path"
	"sort"
	"strings"

	"copysse/internal/app"
	"copysse/internal/infra/text"
)

// bundleRollout es un rollout del paquete ya validado.
type bundleRollout struct {
	ID       string // en minúsculas
	RelPath  string // relativa a sessions/ con '/': YYYY/MM/DD/rollout-….jsonl
	Subagent bool
}

// bundleContent es lo que trae un paquete de Codex.
type bundleContent struct {
	rollouts []bundleRollout
	index    map[string]indexEntry // líneas de índice del paquete (nil si no trae)
}

// manifestIDs valida los IDs del manifiesto (no confiable) y devuelve el
// conjunto de IDs en minúsculas. La herramienta ya la comprobó app.
func manifestIDs(m app.Manifest) (map[string]bool, error) {
	if len(m.Sessions) == 0 {
		return nil, errors.New("el paquete no contiene sesiones")
	}
	want := map[string]bool{}
	for _, s := range m.Sessions {
		if !IsSessionID(s.ID) {
			return nil, fmt.Errorf("el paquete trae un ID de sesión no válido: %q", text.Sanitize(s.ID))
		}
		id := strings.ToLower(s.ID)
		if want[id] {
			return nil, fmt.Errorf("el paquete repite la sesión %s", id)
		}
		want[id] = true
	}
	return want, nil
}

// readBundle valida los archivos del paquete: solo codex/session_index.jsonl
// y codex/sessions/YYYY/MM/DD/rollout-<fecha>-<id>.jsonl, uno por sesión del
// manifiesto y con el mismo id en su cabecera session_meta.
func readBundle(src app.BundleView, want map[string]bool) (*bundleContent, error) {
	c := &bundleContent{}
	got := map[string]bool{}
	for _, f := range src.Manifest().Files {
		if f.Path == bundleIndex {
			idx, err := readBundleIndex(src, want)
			if err != nil {
				return nil, err
			}
			c.index = idx
			continue
		}
		r, err := checkBundleRollout(src, f.Path, want, got)
		if err != nil {
			return nil, err
		}
		c.rollouts = append(c.rollouts, r)
	}
	for id := range want {
		if !got[id] {
			return nil, fmt.Errorf("falta en el paquete el rollout de la sesión %s", id)
		}
	}
	sort.Slice(c.rollouts, func(i, j int) bool { return c.rollouts[i].RelPath < c.rollouts[j].RelPath })
	return c, nil
}

// checkBundleRollout valida un archivo de sesión del paquete.
func checkBundleRollout(src app.BundleView, p string, want, got map[string]bool) (bundleRollout, error) {
	srel, isSession := strings.CutPrefix(p, bundleSessions)
	id, expect, okName := ParseRolloutName(path.Base(srel))
	if !isSession || !okName || srel != expect {
		return bundleRollout{}, fmt.Errorf("archivo inesperado en un paquete de Codex: %s", text.Sanitize(p))
	}
	id = strings.ToLower(id)
	switch {
	case !want[id]:
		return bundleRollout{}, fmt.Errorf("el paquete trae la sesión %s pero el manifiesto no la lista", id)
	case got[id]:
		return bundleRollout{}, fmt.Errorf("el paquete trae la sesión %s dos veces", id)
	}
	got[id] = true
	r, err := readBundleHeader(src, p)
	if err != nil {
		return bundleRollout{}, err
	}
	switch {
	case r.MetaID == "":
		return bundleRollout{}, fmt.Errorf("la sesión %s no empieza con una cabecera session_meta", short(id))
	case !strings.EqualFold(r.MetaID, id):
		return bundleRollout{}, fmt.Errorf("la sesión %s tiene en su cabecera otro id", short(id))
	}
	return bundleRollout{ID: id, RelPath: srel, Subagent: r.isSubagent()}, nil
}

func readBundleHeader(src app.BundleView, p string) (*rollout, error) {
	rc, err := src.Open(p)
	if err != nil {
		return nil, fmt.Errorf("abrir %s del paquete: %w", text.Sanitize(p), err)
	}
	defer rc.Close()
	r := &rollout{}
	if err := r.scan(rc); err != nil {
		return nil, fmt.Errorf("leer %s del paquete: %w", text.Sanitize(p), err)
	}
	return r, nil
}
