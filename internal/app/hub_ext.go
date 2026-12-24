package app

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"copysse/internal/domain"
	"copysse/internal/infra/text"
)

// Las extensiones van en el índice del workspace, junto a las conversaciones.
// Las de «personal» son la excepción (domain.ExtSpace): un espacio aparte, con
// la misma llave, su propio índice y sus propios objetos. Un copysse que no las
// conoce nunca lo lee ni lo escribe, así que no puede perder su índice ni tomar
// sus objetos por huérfanos; los demás workspaces no los abre.

// extSpaceOf es el espacio donde están las extensiones de un workspace.
func extSpaceOf(workspace string) string {
	if workspace == domain.PersonalSpace {
		return domain.ExtSpace
	}
	return workspace
}

// workspaceOfSpace es el workspace de un espacio (extSpaceOf al revés).
func workspaceOfSpace(space string) string {
	if space == domain.ExtSpace {
		return domain.PersonalSpace
	}
	return space
}

// extView es el espacio de las extensiones leído. missing: aún no existe en
// el servidor (lo crea la primera subida).
type extView struct {
	*view
	workspace string // el del usuario (space puede ser domain.ExtSpace)
	missing   bool
}

// openExts lee el espacio de las extensiones. Nunca el de un grupo: allí
// serían código de otra persona.
func (h *Hub) openExts(ctx context.Context, tg HubTarget) (*extView, error) {
	if teamOf(tg) != "" {
		return nil, errExtTeam
	}
	base, err := h.locateSpace(ctx, tg)
	if err != nil {
		return nil, err
	}
	v := &extView{view: base, workspace: base.space}
	v.space = extSpaceOf(v.workspace)
	if err := h.unlock(ctx, base, v.workspace); err != nil {
		return nil, notJoined(v.srv, err)
	}
	if err := h.loadState(ctx, base); err != nil {
		return nil, err
	}
	if err := h.reloadExts(ctx, v); err != nil {
		return v, h.whyUnreadable(ctx, base, v.workspace, err)
	}
	return v, nil
}

// useExts es openExts y deja el workspace como el último usado.
func (h *Hub) useExts(ctx context.Context, tg HubTarget) (*extView, error) {
	v, err := h.openExts(ctx, tg)
	if err != nil {
		return nil, err
	}
	return v, h.used(ctx, v.srv, tg, v.workspace)
}

// errExtTeam: las extensiones no van a un grupo.
var errExtTeam = usageError("las skills y demás extensiones solo van a tus workspaces: en un grupo serían código de otra persona")

// reloadExts vuelve a leer el índice. Que el espacio no exista es lo normal
// antes de la primera subida; si este equipo ya lo había visto, es que
// alguien lo quitó del servidor.
func (h *Hub) reloadExts(ctx context.Context, v *extView) error {
	err := h.reload(ctx, v.view)
	v.missing = errors.Is(err, ErrHubMissing) && v.space == domain.ExtSpace
	switch {
	case v.missing && v.state.MaxRev > 0:
		return integrityError("las extensiones ya no están en el servidor y este equipo las había visto (índice %d): "+
			"alguien pudo haber vuelto atrás el almacén", v.state.MaxRev)
	case v.missing:
		v.head, v.index = domain.HubHead{}, newIndex(v.space)
	case err != nil:
		return err
	}
	for _, x := range v.index.Exts { // lo subió otro copysse, quizá sin tapar
		x.Description = h.d.Secrets.Redact(x.Description)
	}
	dropStaleExts(v.view)
	return nil
}

// extSpaceKey es lo que se deja en key.age del espacio de las extensiones: no
// hay otra llave que la del espacio personal, así que tampoco una copia que
// siga valiendo si se cambia su frase.
const extSpaceKey = "la llave de este espacio es la del espacio personal\n"

// createExts crea el espacio en el servidor si falta.
func (h *Hub) createExts(ctx context.Context, admin HubAdmin, v *extView) error {
	if !v.missing {
		return nil
	}
	info := domain.SpaceInfo{Name: domain.ExtSpace, Kind: domain.SpacePersonal, Recipient: v.recipient, CreatedAt: h.now()}
	if err := admin.InitSpace(ctx, v.srv, info, []byte(extSpaceKey)); err != nil && !errors.Is(err, ErrHubExists) {
		return fmt.Errorf("preparar el sitio de las extensiones en el servidor: %w", err)
	}
	return h.reloadExts(ctx, v)
}

// dropStaleExts olvida las bases que ya no son de la línea del servidor
// (como dropStaleBases).
func dropStaleExts(v *view) {
	for place, bases := range v.state.Exts {
		for key, b := range bases {
			if b == nil || !v.index.Exts[key].Continues(b, v.state.MaxRev) {
				delete(bases, key)
			}
		}
		if len(bases) == 0 {
			delete(v.state.Exts, place)
		}
	}
}

// extBase es lo último sincronizado de key en place (nil si nunca).
func extBase(v *view, place, key string) *domain.ExtBase { return v.state.Exts[place][key] }

func setExtBase(v *view, place, key string, r *domain.HubExtRev, hash string) {
	if v.state.Exts == nil {
		v.state.Exts = map[string]map[string]*domain.ExtBase{}
	}
	if v.state.Exts[place] == nil {
		v.state.Exts[place] = map[string]*domain.ExtBase{}
	}
	v.state.Exts[place][key] = &domain.ExtBase{Rev: r.N, Object: r.Object, Hash: hash}
}

// extPlace es dónde está una extensión en este equipo: la cuenta o, si la
// comparten todas, la herramienta.
func extPlace(tool domain.ToolID, account string, scope domain.ExtScope) string {
	if scope == domain.ScopeMachine {
		return string(tool) + ":*"
	}
	return string(tool) + ":" + account
}

// classifyExt es la tabla de docs/SERVIDOR.md §2.4 con el hash del contenido
// en lugar del registro: local es el de aquí ("" = no está), base lo último
// sincronizado aquí y head la última versión del servidor.
func classifyExt(local string, base *domain.ExtBase, head *domain.HubExtRev) SyncStatus {
	switch {
	case local == "" && head == nil:
		return SyncNone
	case local == "":
		return SyncServerOnly
	case head == nil:
		return SyncLocalOnly
	case local == head.Hash:
		return SyncUpToDate
	case base == nil || base.Rev == 0 || base.Rev > head.N:
		return SyncDiverged
	}
	return classifyExtBase(local == base.Hash, base.Rev == head.N)
}

// classifyExtBase es classifyExt con los tres lados: same, si lo de aquí
// sigue como se sincronizó, y last, si el servidor no avanzó.
func classifyExtBase(same, last bool) SyncStatus {
	switch {
	case same && last:
		return SyncUpToDate // se instaló así (otra herramienta cambia algo al instalar)
	case last:
		return SyncLocalNewer
	case same:
		return SyncServerNewer
	}
	return SyncDiverged
}

// checkExts valida las extensiones de un índice, aunque esté autenticado y
// aunque no sea el de ExtSpace: sus objetos cuentan para la limpieza.
func checkExts(idx *domain.HubIndex) error {
	for key, x := range idx.Exts {
		if x == nil || !x.Tool.Valid() || !x.Kind.Valid() || !plainName(x.Name) || key != x.Key() {
			return integrityError("el índice tiene una extensión no válida")
		}
		if x.Born < 0 || x.Born > idx.Rev {
			x.Born = 0
		}
		if err := checkExtRevs(x.Revs, idx.Rev); err != nil {
			return err
		}
	}
	return nil
}

func checkExtRevs(revs []domain.HubExtRev, indexRev int) error {
	prev := 0
	for _, r := range revs {
		if !domain.ValidObject(r.Object) || !domain.ValidObject(r.Hash) {
			return integrityError("el índice nombra un objeto no válido")
		}
		if r.N <= prev || r.N > indexRev+domain.MaxRevAhead || min(r.Size, r.Bytes, int64(r.Files)) < 0 {
			return integrityError("el índice tiene una versión no válida")
		}
		prev = r.N
	}
	return nil
}

// extRefs son las extensiones del índice que nombra ref: «herramienta:tipo:
// nombre» o «tipo:nombre» (puede estar en varias herramientas).
func extRefs(idx *domain.HubIndex, ref string) []*domain.HubExt {
	var out []*domain.HubExt
	norm := domain.NormalizeExtName(ref)
	for _, x := range idx.SortedExts() {
		if x.Key() == norm || domain.ExtKey(x.Kind, x.Name) == norm {
			out = append(out, x)
		}
	}
	return out
}

// pickExt es la extensión que nombra ref y la versión que lleva («@N»; 0 si
// no lleva). Un nombre puede acabar en «@N»: entero manda.
func pickExt(v *view, ref string) (*domain.HubExt, int, error) {
	found, rev := extRefs(v.index, ref), 0
	if i := strings.LastIndex(ref, "@"); len(found) == 0 && i > 0 {
		n, err := strconv.Atoi(ref[i+1:])
		if err != nil || n < 1 {
			return nil, 0, usageError("la versión de %s no es válida: la referencia es TIPO:NOMBRE@VERSIÓN", text.Sanitize(ref))
		}
		if found, rev = extRefs(v.index, ref[:i]), n; len(found) == 0 {
			return nil, 0, fmt.Errorf("%w (%s): ya no está en el servidor. No se hizo nada", ErrExtChanged, text.Sanitize(ref))
		}
	}
	switch len(found) {
	case 1:
		return found[0], rev, nil
	case 0:
		return nil, 0, usageHint("no hay ninguna extensión "+text.Sanitize(ref)+" en "+storedPlace(v),
			" (míralas con «copysse ext pull --list»)")
	}
	var keys []string
	for _, x := range found {
		keys = append(keys, x.Key())
	}
	return nil, 0, usageError("%s está varias veces en el servidor: elige una de %s", text.Sanitize(ref), strings.Join(keys, ", "))
}

// withRev comprueba la versión pedida (0 = la última, sin exigirla).
func withRev(x *domain.HubExt, rev int) error {
	if rev != 0 && x.Head().N != rev {
		return extChanged(x)
	}
	return nil
}

func extChanged(x *domain.HubExt) error {
	return fmt.Errorf("%w (%s): otro equipo la subió o la borró. No se hizo nada; vuelve a mirarla", ErrExtChanged, x.Key())
}
