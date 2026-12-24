package app

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"strings"

	"copysse/internal/domain"
)

// ServerContentDeps son las dependencias de ServerContent; todas
// obligatorias salvo Skills (nil = no se miran) y Bundles.
type ServerContentDeps struct {
	Hub     *Hub
	Handoff *Handoff // los traspasos de este equipo
	Skills  StoredSkills
	// Loose, opcional, es lo suelto del servidor.
	Loose LooseLister
	// Bundles abre paquetes extrayéndolos dentro de dir (nil = los de
	// Sessions, en la carpeta temporal), como SkillsDeps.Bundles.
	Bundles func(dir string) BundleIO
}

// StoredSkills dice qué skills hay guardadas en un espacio (Skills).
type StoredSkills interface {
	RemoteList(ctx context.Context, tg HubTarget) (*HubExtList, error)
}

// LooseLister dice qué hay suelto en un servidor (Loose).
type LooseLister interface {
	List(ctx context.Context, server string) (*LooseListResult, error)
}

// ServerContent enseña lo que hay en el servidor (los traspasos y lo
// guardado en cada espacio) y borra de él conversaciones guardadas. Se
// construye con NewServerContent.
type ServerContent struct{ d ServerContentDeps }

// NewServerContent valida las dependencias.
func NewServerContent(d ServerContentDeps) (*ServerContent, error) {
	if err := requireDeps("ServerContent", has("Hub", d.Hub != nil), has("Handoff", d.Handoff != nil)); err != nil {
		return nil, err
	}
	return &ServerContent{d: d}, nil
}

// ServerShowRequest es `server show`.
type ServerShowRequest struct {
	Server string // "" = el único o el de por defecto; el de un grupo, solo ese grupo
	Team   string // solo ese grupo
	Space  string // solo ese workspace del servidor propio
}

// ServerWork es «Trabajando allí»: los traspasos de este equipo con el
// servidor, también los que se trajeron y se quedaron (Record.Kept). Con
// Err, no se pudieron leer.
type ServerWork struct {
	Handoffs []HandoffLine
	Err      error
}

// ServerAccounts son las cuentas subidas (el registro de entregas).
type ServerAccounts struct {
	Deliveries []DeliveryLine
	Err        error
}

// ServerSkills son las skills subidas (de todos los workspaces que se leyeron:
// cada una dice el suyo).
type ServerSkills struct {
	List *HubExtList // nil si no se miran o con Err
	Err  error
}

// ServerLoose es lo suelto.
type ServerLoose struct {
	List *LooseListResult // nil si no se mira o con Err
	Err  error
}

// ServerShowResult es lo que hay en el servidor.
type ServerShowResult struct {
	// Server es el servidor personal (cero si solo se miran grupos).
	Server  domain.Server
	Working ServerWork
	// Spaces es «Guardado allí»: cada workspace y cada grupo de los servidores
	// de grupo de este equipo. El que no se pudo leer lleva Err.
	Spaces []HubSpaceContent
	// Accounts, Skills y Loose, del servidor propio (vacíos si solo se miran
	// grupos; Loose, tampoco con Space).
	Accounts ServerAccounts
	Skills   ServerSkills
	Loose    ServerLoose
}

// Show lee todos los bloques. Solo lee: en el servidor no cambia nada. Lo que
// falla (sin red, sin la llave, sin unirse al grupo) sale en su bloque y lo
// demás se enseña igual.
func (c *ServerContent) Show(ctx context.Context, req ServerShowRequest) (*ServerShowResult, error) {
	list, err := c.servers(ctx, req)
	if err != nil {
		return nil, err
	}
	out := &ServerShowResult{}
	for _, srv := range list {
		if srv.Team == "" {
			out.Server = srv
			out.Working = c.working(ctx, srv)
			if req.Space == "" {
				out.Loose = c.loose(ctx, srv)
			}
		}
		for _, p := range c.places(ctx, srv, req.Space) {
			out.Spaces = append(out.Spaces, c.space(ctx, p))
			if srv.Team == "" && !p.locked {
				c.addAccounts(ctx, p, &out.Accounts)
				c.addSkills(ctx, p, &out.Skills)
			}
		}
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return out, nil
}

func (c *ServerContent) working(ctx context.Context, srv domain.Server) ServerWork {
	ls, err := c.d.Handoff.Status(ctx, HandoffStatusRequest{Server: srv.Name, All: true})
	return ServerWork{Handoffs: ls, Err: err}
}

// places son los sitios que se miran de srv. Si no se puede ni preguntar, uno
// solo, y que lo diga su bloque.
func (c *ServerContent) places(ctx context.Context, srv domain.Server, space string) []spacePlace {
	if srv.Team == "" && space != "" {
		return []spacePlace{workspacePlace(srv, space, false)}
	}
	ps, err := c.d.Hub.places(ctx, srv)
	if err != nil {
		return []spacePlace{workspacePlace(srv, domain.PersonalSpace, false)}
	}
	return ps
}

func (c *ServerContent) loose(ctx context.Context, srv domain.Server) ServerLoose {
	if c.d.Loose == nil {
		return ServerLoose{}
	}
	ls, err := c.d.Loose.List(ctx, srv.Name)
	return ServerLoose{List: ls, Err: err}
}

func (c *ServerContent) addAccounts(ctx context.Context, p spacePlace, out *ServerAccounts) {
	ls, err := c.d.Hub.Deliveries(ctx, p.tg)
	if err != nil && out.Err == nil {
		out.Err = notJoined(p.srv, err)
	}
	out.Deliveries = append(out.Deliveries, ls...)
}

func (c *ServerContent) addSkills(ctx context.Context, p spacePlace, out *ServerSkills) {
	if c.d.Skills == nil || out.Err != nil {
		return
	}
	ls, err := c.d.Skills.RemoteList(ctx, p.tg)
	switch {
	case err != nil:
		*out = ServerSkills{Err: notJoined(p.srv, err)}
	case out.List == nil:
		out.List = ls
	default:
		out.List.Exts = append(out.List.Exts, ls.Exts...)
		out.List.Size += ls.Size
	}
}

func (c *ServerContent) space(ctx context.Context, p spacePlace) HubSpaceContent {
	bad := HubSpaceContent{Server: p.srv.Name, Space: cmp.Or(p.srv.Team, p.tg.Workspace), Team: p.srv.Team != ""}
	if p.locked {
		bad.Locked, bad.Err = true, spaceLocked(p.srv, p.tg.Workspace)
		return bad
	}
	res, err := c.d.Hub.Stored(ctx, p.tg)
	if err != nil {
		bad.Err = notJoined(p.srv, err)
		return bad
	}
	c.keepHandedOff(ctx, res.Chats)
	return *res
}

// keepHandedOff marca las que no se pueden borrar por tener un traspaso de este
// equipo. Si no se pueden leer, ninguna se puede.
func (c *ServerContent) keepHandedOff(ctx context.Context, chats []HubStoredChat) {
	recs, err := c.d.Handoff.d.Records.List(ctx)
	for i := range chats {
		ch := &chats[i]
		if err != nil && ch.Keep == nil {
			ch.Keep = fmt.Errorf("leer los traspasos de este equipo: %w", err)
		}
		for _, r := range recs {
			if r.Chat == ch.ID && r.Tool == ch.Tool {
				ch.Keep = handedOff(ch.ID, r)
			}
		}
	}
}

// notJoined dice, sin nombrar la CLI en la app, que a este equipo le falta
// la llave del espacio.
func notJoined(srv domain.Server, err error) error {
	var hinted *HintError
	if !errors.Is(err, ErrNotConnected) || srv.Team == "" && errors.As(err, &hinted) {
		return err // ya dice qué workspace es y cómo abrirlo
	}
	base, cli, step := "este equipo no tiene la llave de tu espacio en "+srv.Name,
		": quita el servidor y vuelve a añadirlo con «copysse server add»", StepServers
	if srv.Team != "" {
		base, cli, step = "este equipo no se ha unido al grupo "+srv.Team, ": únete con «copysse team join "+srv.Team+"»", StepTeams
	}
	return WithSteps(fmt.Errorf("%w: %s%s", ErrNotConnected, base, cli), base, step)
}

// servers son los servidores que se miran: con Team, el de ese grupo; si el
// nombrado es el de un grupo, solo él; si no, el personal (el nombrado, el
// único o el de por defecto) y los de todos los grupos de este equipo. Sin
// ningún servidor personal, solo los grupos.
func (c *ServerContent) servers(ctx context.Context, req ServerShowRequest) ([]domain.Server, error) {
	repo := c.d.Hub.d.Servers
	if req.Team != "" {
		if err := domain.ValidTeamName(req.Team); err != nil {
			return nil, usageError("%v", err)
		}
		srv, err := resolveFor(ctx, repo, req.Server, req.Team)
		return []domain.Server{srv}, err
	}
	list, err := repo.ListServers(ctx)
	if err != nil {
		return nil, err
	}
	var teams []domain.Server
	personal := false
	for _, s := range list {
		switch {
		case s.Team == "":
			personal = true
		case s.Name == req.Server:
			return []domain.Server{s}, nil
		default:
			teams = append(teams, s)
		}
	}
	if !personal && req.Server == "" && len(teams) > 0 {
		return teams, nil
	}
	srv, err := resolveFor(ctx, repo, req.Server, "")
	if err != nil {
		return nil, err
	}
	return append([]domain.Server{srv}, teams...), nil
}

// Versions son las versiones guardadas del chat ref (id, principio de su id
// o «herramienta:id»), buscado en los mismos espacios que Show o, si se
// nombra el servidor, solo en el suyo: así se elige cuál si está en varios.
func (c *ServerContent) Versions(ctx context.Context, req ServerShowRequest, ref string) (*HubChatVersions, error) {
	hit, err := c.locate(ctx, req, ref)
	if err != nil {
		return nil, err
	}
	out := c.d.Hub.storedVersions(ctx, hit.v, hit.ch)
	return out, c.d.Hub.saveState(ctx, hit.v)
}

// storedHit es un chat guardado y su espacio, ya leído.
type storedHit struct {
	v  *view
	ch *domain.HubChat
}

// locate busca el único chat de ref. Ninguno o varios es un error de uso.
func (c *ServerContent) locate(ctx context.Context, req ServerShowRequest, ref string) (*storedHit, error) {
	list, err := c.servers(ctx, req)
	if err != nil {
		return nil, err
	}
	if req.Server != "" {
		list = list[:1] // el nombrado va primero
	}
	var all []spacePlace
	for _, srv := range list {
		all = append(all, c.places(ctx, srv, req.Space)...)
	}
	var found []*storedHit
	var places []string
	var failed error
	for _, p := range all {
		hit, err := c.locateIn(ctx, p, ref)
		switch {
		case errors.Is(err, ErrUsage) || ctx.Err() != nil:
			return nil, err
		case err != nil && failed == nil:
			failed = notJoined(p.srv, err)
		case hit != nil:
			found = append(found, hit)
			places = append(places, storedPlace(hit.v))
		}
	}
	return onlyHit(found, places, failed, ref)
}

// onlyHit es el único chat encontrado.
func onlyHit(found []*storedHit, places []string, failed error, ref string) (*storedHit, error) {
	switch {
	case len(found) == 1:
		return found[0], nil
	case len(found) > 1:
		return nil, usageHint("esa conversación está guardada en varios sitios: "+strings.Join(places, ", "),
			"; elige uno con --space, --team o --server")
	case failed != nil:
		return nil, failed
	}
	return nil, noStored(ref, " en el servidor")
}

// locateIn busca ref en el sitio p (nil si no está).
func (c *ServerContent) locateIn(ctx context.Context, p spacePlace, ref string) (*storedHit, error) {
	if p.locked {
		return nil, spaceLocked(p.srv, p.tg.Workspace)
	}
	h := c.d.Hub
	v, err := h.open(ctx, p.tg)
	if err != nil {
		return nil, err
	}
	found := findStored(v.index, ref)
	switch len(found) {
	case 0:
		return nil, h.saveState(ctx, v)
	case 1:
		return &storedHit{v: v, ch: found[0]}, nil
	}
	return nil, manyStored(ref, len(found))
}
