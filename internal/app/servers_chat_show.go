package app

import (
	"context"
	"errors"
	"fmt"
	"path"
	"path/filepath"
	"strings"

	"copysse/internal/domain"
)

// ServerChatShowRequest es `server chat show`.
type ServerChatShowRequest struct {
	Server string // como ServerShowRequest
	Team   string
	Space  string
	// Ref es el id, el principio de su id o «herramienta:id», con «@N» para
	// otra versión guardada que la última.
	Ref  string
	Page TranscriptPage
}

// ServerChatTranscript es una página de una conversación guardada en el
// servidor. El texto no es confiable, como en ChatTranscript.
type ServerChatTranscript struct {
	Server  string
	Space   string
	Team    bool
	Chat    HubStoredChat
	Version HubChatVersion // la que se leyó
	Page    domain.Transcript
}

// ShowChat lee los mensajes de una conversación guardada en el servidor, con
// el mismo TranscriptReader que Chats.Show. No instala nada: lo bajado y lo
// descifrado pasan por carpetas temporales 0700 de este equipo que se borran
// antes de volver, también si falla o se cancela (si el proceso muere de
// golpe, las barre el siguiente arranque, sin esperar: infra/scratch). Solo
// anota la revisión del índice que vio (SyncState.MaxRev), como server show: así se
// nota después si el servidor retrocede.
func (c *ServerContent) ShowChat(ctx context.Context, req ServerChatShowRequest) (*ServerChatTranscript, error) {
	if req.Page.Limit < 0 {
		return nil, usageError("el número de mensajes no puede ser negativo")
	}
	if req.Page.Limit == 0 {
		req.Page.Limit = DefaultPage
	}
	hit, rev, err := c.locateRev(ctx, ServerShowRequest{Server: req.Server, Team: req.Team, Space: req.Space}, req.Ref)
	if err != nil {
		return nil, err
	}
	rd, err := c.reader(hit.ch.Tool)
	if err != nil {
		return nil, err
	}
	page, err := c.readStored(ctx, hit, rev, rd, req.Page)
	if err != nil {
		return nil, err
	}
	h := c.d.Hub
	out := &ServerChatTranscript{Server: hit.v.srv.Name, Space: hit.v.space, Team: hit.v.team, Chat: h.storedChat(ctx, hit.v, hit.ch),
		Version: versionOf(*rev), Page: *page}
	return out, h.saveState(ctx, hit.v)
}

// locateRev busca la única conversación de ref y la versión que nombra (la
// última, sin «@N»).
func (c *ServerContent) locateRev(ctx context.Context, req ServerShowRequest, ref string) (*storedHit, *domain.HubChatRev, error) {
	id, n, err := splitRef(ref)
	if err != nil {
		return nil, nil, err
	}
	hit, err := c.locate(ctx, req, id)
	if err != nil {
		return nil, nil, err
	}
	rev := hit.ch.Head()
	if n != 0 {
		rev = hit.ch.Rev(n)
	}
	if rev == nil {
		return nil, nil, usageHint(fmt.Sprintf("de la conversación %s no se guarda la versión %d", shortID(hit.ch.ID), n),
			" (míralas con «copysse server show --versions "+shortID(hit.ch.ID)+"»)")
	}
	return hit, rev, nil
}

// fetchStored baja la versión rev a dir, la descifra y dice dónde quedó su
// paquete.
func (c *ServerContent) fetchStored(ctx context.Context, hit *storedHit, rev *domain.HubChatRev, dir string) (string, error) {
	h := c.d.Hub
	err := h.fetch(ctx, hit.v, []HubObject{{Name: rev.Object, Size: rev.Size}}, dir)
	if errors.Is(err, ErrObjectGone) {
		err = h.goneObjects(ctx, hit.v, []*domain.HubChat{hit.ch}, err)
	}
	if err != nil {
		return "", err
	}
	return h.unseal(hit.v, rev.Object, dir, filepath.Join(dir, "chat"+BundleExt))
}

// reader es el TranscriptReader de la herramienta.
func (c *ServerContent) reader(tool domain.ToolID) (TranscriptReader, error) {
	tools := c.d.Hub.d.Tools
	t, err := lookupTool(tools, tool)
	if err != nil {
		return nil, err
	}
	rd, ok := As[TranscriptReader](t)
	if !ok {
		return nil, &chatUnsupportedError{msg: "leer el chat no está disponible para " + toolName(tools, tool)}
	}
	return rd, nil
}

// readStored baja y descifra la versión rev y lee de ella la página p.
func (c *ServerContent) readStored(ctx context.Context, hit *storedHit, rev *domain.HubChatRev, rd TranscriptReader, p TranscriptPage) (
	_ *domain.Transcript, err error) {
	h := c.d.Hub
	dir, done, err := h.scratch()
	if err != nil {
		return nil, err
	}
	defer done(&err)
	plain, err := c.fetchStored(ctx, hit, rev, dir)
	if err != nil {
		return nil, err
	}
	b, err := c.bundles(dir).Extract(ctx, plain)
	if err != nil {
		return nil, fmt.Errorf("abrir la conversación %s: %w", shortID(hit.ch.ID), err)
	}
	defer func() { err = errors.Join(err, b.Close()) }()
	return readBundleChat(ctx, b, hit.ch, rd, p)
}

func (c *ServerContent) bundles(dir string) BundleIO {
	if c.d.Bundles == nil {
		return c.d.Hub.d.Sessions.d.Bundles
	}
	return c.d.Bundles(dir)
}

// readBundleChat lee la página p del registro de ch dentro del paquete, que
// tiene que ser de su herramienta y traer justo esa conversación.
func readBundleChat(ctx context.Context, b ExtractedBundle, ch *domain.HubChat, rd TranscriptReader, p TranscriptPage) (*domain.Transcript, error) {
	m := b.Manifest()
	var found *domain.Session
	for i, s := range m.Sessions {
		if s.ID == ch.ID {
			found = &m.Sessions[i]
		}
	}
	if m.IsExtensions() || m.Tool != ch.Tool || found == nil {
		return nil, integrityError("el objeto de la conversación %s trae otra cosa", shortID(ch.ID))
	}
	log := bundleLog(m, ch.ID)
	if log == nil {
		return nil, integrityError("el objeto de la conversación %s no trae su registro", shortID(ch.ID))
	}
	return rd.ReadTranscript(ctx, domain.Account{Tool: ch.Tool}, domain.Chat{Session: *found, LogSize: log.Size,
		Log: filepath.Join(b.Root(), filepath.FromSlash(log.Path))}, p)
}

// bundleLog es el registro de la conversación id en un paquete: el .jsonl que
// se llama como ella o, como los de Codex, acaba en su id (el menos profundo,
// si hay varios). nil si no está.
func bundleLog(m Manifest, id string) *BundleFile {
	var out *BundleFile
	for i, f := range m.Files {
		base, ok := strings.CutSuffix(path.Base(f.Path), ".jsonl")
		if !ok || id == "" || base != id && !strings.HasSuffix(base, "-"+id) {
			continue
		}
		if out == nil || strings.Count(f.Path, "/") < strings.Count(out.Path, "/") {
			out = &m.Files[i]
		}
	}
	return out
}
