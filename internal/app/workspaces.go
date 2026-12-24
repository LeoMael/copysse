package app

import (
	"context"
	"errors"
	"fmt"

	"copysse/internal/domain"
)

// WorkspacesDeps son las dependencias de Workspaces; todas obligatorias.
type WorkspacesDeps struct {
	Hub   *Hub // con Memo y Spaces
	Admin HubAdmin
	Pairs HubPairs
	Codes CodeMaker
}

// Workspaces lista, crea, abre y borra los workspaces de un servidor propio
// (docs/DISENO_v0.5.0.md §6). Se construye con NewWorkspaces.
type Workspaces struct{ d WorkspacesDeps }

// NewWorkspaces valida las dependencias.
func NewWorkspaces(d WorkspacesDeps) (*Workspaces, error) {
	if err := requireDeps("Workspaces", has("Hub", d.Hub != nil && d.Hub.d.Memo != nil && d.Hub.d.Spaces != nil),
		has("Admin", d.Admin != nil), has("Pairs", d.Pairs != nil), has("Codes", d.Codes != nil)); err != nil {
		return nil, err
	}
	return &Workspaces{d: d}, nil
}

// WorkspaceNewRequest es `space new`.
type WorkspaceNewRequest struct {
	Server, Name string
	Encrypted    bool // con frase; si no, sin cifrar (peligro: plain_space)
	// Recovery, si no es nil, recibe el código de recuperación que hace de frase
	// (así no se pide una). Se llama justo antes de crear el workspace: si no lo
	// puede guardar, no se crea nada.
	Recovery func(code string) error
}

// WorkspacePreview es lo que se va a crear o a borrar.
type WorkspacePreview struct {
	Server domain.Server
	Remove bool
	Line   WorkspaceLine
	// Also: con «personal» se borran también sus skills, que van aparte.
	Also   []string
	DryRun bool
}

func (*WorkspacePreview) isPreview() {}

// WorkspaceResult es el resultado de New y Open.
type WorkspaceResult struct {
	Server    string
	Name      string
	Encrypted bool
	Created   bool
	Opened    bool // se pidió su frase y quedó abierto aquí
	Already   bool // ya estaba abierto
}

// New crea un workspace, lo deja abierto aquí y como el último usado. Con
// frase, la pide nueva; sin ella, avisa del peligro.
func (w *Workspaces) New(ctx context.Context, req WorkspaceNewRequest, c Confirmer) (*WorkspaceResult, error) {
	srv, err := w.checkNew(ctx, req)
	if err != nil {
		return nil, err
	}
	identity := ""
	if req.Encrypted {
		identity, err = w.createLocked(ctx, srv, req)
	} else {
		err = w.createPlain(ctx, srv, req.Name, c)
	}
	if errors.Is(err, ErrHubExists) {
		return nil, workspaceExists(srv, req.Name)
	}
	if err != nil {
		return nil, err
	}
	res := &WorkspaceResult{Server: srv.Name, Name: req.Name, Encrypted: req.Encrypted, Created: true}
	// Lo que hubiera aquí con ese nombre era de otro que ya no existe.
	return res, w.keep(ctx, srv, req.Name, identity, !req.Encrypted)
}

func (w *Workspaces) checkNew(ctx context.Context, req WorkspaceNewRequest) (domain.Server, error) {
	if req.Recovery != nil && !req.Encrypted {
		return domain.Server{}, usageError("un workspace sin cifrar no lleva código de recuperación")
	}
	if err := domain.ValidWorkspaceName(req.Name); err != nil {
		return domain.Server{}, usageError("%v", err)
	}
	if req.Name == domain.PersonalSpace && !req.Encrypted {
		return domain.Server{}, usageError("el workspace personal va siempre con frase: elige otro nombre para uno sin cifrar")
	}
	h := w.d.Hub
	srv, err := resolveFor(ctx, h.d.Servers, req.Server, "")
	if err != nil {
		return srv, err
	}
	_, err = h.workspaceInfo(ctx, srv, req.Name) // antes de pedir una frase o de avisar
	switch {
	case err == nil:
		return srv, workspaceExists(srv, req.Name)
	case errors.Is(err, ErrHubMissing):
		return srv, nil
	}
	return srv, err
}

func workspaceExists(srv domain.Server, name string) error {
	base := fmt.Sprintf("ya hay un workspace %s en %s", name, srv.Name)
	return WithSteps(fmt.Errorf("%w: %s: elige otro nombre o ábrelo con «copysse space open %s»", ErrHubExists, base, name),
		base+": elige otro nombre", StepServers)
}

// createLocked crea uno con frase; «personal» es el de siempre, que entiende
// también un copysse anterior.
func (w *Workspaces) createLocked(ctx context.Context, srv domain.Server, req WorkspaceNewRequest) (string, error) {
	o, name := w.opener(), req.Name
	if req.Recovery != nil {
		o.newPass = func() (string, error) { return w.recoveryCode(req.Recovery) }
	}
	if name == domain.PersonalSpace {
		return o.create(ctx, srv, name, domain.SpacePersonal)
	}
	id, rcp, wrapped, err := o.newKey(ctx)
	if err != nil {
		return "", err
	}
	info := domain.WorkspaceInfo{Name: name, Kind: domain.SpaceWorkspace, Encrypted: true, CreatedAt: w.d.Hub.now().UTC()}
	return id, w.d.Hub.d.Spaces.NewWorkspace(ctx, srv, info, rcp, wrapped)
}

func (w *Workspaces) createPlain(ctx context.Context, srv domain.Server, name string, c Confirmer) error {
	info := domain.WorkspaceInfo{Name: name, Kind: domain.SpaceWorkspace, CreatedAt: w.d.Hub.now().UTC()}
	pv := &WorkspacePreview{Server: srv, Line: WorkspaceLine{WorkspaceInfo: info, Open: true}}
	ask := domain.Confirmation{ID: domain.ConfirmPlainSpace, Danger: true, Text: fmt.Sprintf(
		"El workspace %s irá SIN CIFRAR en %s: %s. No se puede cifrar después. ¿Crearlo así?", name, srv.Name, plainRisk)}
	if err := gateAsk(ctx, c, pv, ask); err != nil {
		return err
	}
	return w.d.Hub.d.Spaces.NewWorkspace(ctx, srv, info, "", nil)
}

func (w *Workspaces) opener() spaceOpener {
	d := w.d.Hub.d
	return spaceOpener{admin: w.d.Admin, cipher: d.Cipher, pass: d.Pass, phrases: d.Phrases, clock: d.Clock}
}

// keep guarda lo de un workspace recién creado o abierto, en lugar de lo que
// hubiera con ese nombre, y lo deja como el último usado. identity "" = sin
// cifrar.
func (w *Workspaces) keep(ctx context.Context, srv domain.Server, name, identity string, plainOK bool) error {
	h := w.d.Hub
	ctx = context.WithoutCancel(ctx) // en el servidor ya está hecho
	if err := w.forget(ctx, srv, name); err != nil {
		return err
	}
	if identity != "" {
		if err := h.d.Keys.SaveKey(ctx, srv.Name, name, identity); err != nil {
			return fmt.Errorf("guardar la llave del workspace: %w", err)
		}
	}
	return h.memo(ctx, srv, func(m *domain.WorkspaceMemo) {
		m.Last = name
		m.Known[name] = domain.WorkspaceSeen{Encrypted: identity != "", PlainOK: plainOK, FirstSeen: h.now()}
	})
}

// forget olvida la llave y el estado de un workspace en este equipo.
func (w *Workspaces) forget(ctx context.Context, srv domain.Server, name string) error {
	_, err := w.forgetKey(ctx, srv, name)
	return err
}

func (w *Workspaces) forgetKey(ctx context.Context, srv domain.Server, name string) (had bool, err error) {
	had, err = w.d.Hub.d.Memo.ForgetSpace(ctx, srv.Name, name)
	if err == nil && extSpaceOf(name) != name {
		_, err = w.d.Hub.d.Memo.ForgetSpace(ctx, srv.Name, extSpaceOf(name))
	}
	if err != nil {
		return had, fmt.Errorf("olvidar en este equipo la llave de %s: %w", name, err)
	}
	return had, nil
}

// WorkspaceOpenRequest es `space open`.
type WorkspaceOpenRequest struct {
	Server, Name string
	// Code: con el código que dio otro equipo (Pair) en vez de con su frase.
	Code bool
}

// Open abre aquí un workspace con su frase y lo deja como el último usado. Si
// ya estaba abierto no la pide, salvo que su llave ya no valga (lo borraron y
// lo crearon otra vez).
func (w *Workspaces) Open(ctx context.Context, req WorkspaceOpenRequest) (*WorkspaceResult, error) {
	if err := domain.ValidWorkspaceName(req.Name); err != nil {
		return nil, usageError("%v", err)
	}
	h := w.d.Hub
	srv, err := resolveFor(ctx, h.d.Servers, req.Server, "")
	if err != nil {
		return nil, err
	}
	info, err := h.workspaceInfo(ctx, srv, req.Name)
	if err != nil {
		return nil, err
	}
	res := &WorkspaceResult{Server: srv.Name, Name: info.Name, Encrypted: info.Encrypted}
	works, err := w.opens(ctx, srv, info)
	if err != nil {
		return nil, err
	}
	if works {
		res.Already = info.Encrypted
		return res, h.used(ctx, srv, HubTarget{Workspace: info.Name}, info.Name)
	}
	open := w.opener().open
	if req.Code {
		open = w.openPaired
	}
	id, err := open(ctx, srv, info.Name)
	if err != nil {
		return nil, err
	}
	res.Opened = true
	return res, w.keep(ctx, srv, info.Name, id, false)
}

// opens dice si info ya se puede leer aquí: va sin cifrar o la llave guardada
// abre su índice.
func (w *Workspaces) opens(ctx context.Context, srv domain.Server, info *domain.WorkspaceInfo) (bool, error) {
	h := w.d.Hub
	if err := h.noteSpaces(ctx, srv, *info); err != nil {
		return false, err
	}
	id, err := h.d.Keys.LoadKey(ctx, srv.Name, info.Name)
	if err != nil && !errors.Is(err, ErrNotConnected) {
		return false, err
	}
	hasKey := err == nil
	if !info.Encrypted {
		memo, err := h.d.Memo.LoadMemo(ctx, srv.Name)
		if err == nil && (hasKey || memo.Known[info.Name].Encrypted) {
			err = spaceDowngrade(srv, info.Name)
		}
		return err == nil, err
	}
	if !hasKey {
		return false, nil
	}
	head, data, err := h.d.Reader.Head(ctx, srv, info.Name)
	if err != nil {
		return false, err
	}
	if head.Rev == 0 {
		return true, nil // sin índice no hay con qué comprobarla
	}
	_, err = decodeIndex(h.d.Cipher, id, data)
	return err == nil, nil
}
