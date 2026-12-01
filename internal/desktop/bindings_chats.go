package desktop

import (
	"context"
	"errors"
	"time"

	"copysse/internal/app"
	"copysse/internal/domain"
	"copysse/internal/present"
)

// Gestión → Conversaciones (docs/DISENO_v0.4.0.md §3): listar, ver, leer y
// mover a la papelera las conversaciones de este equipo. Nada se conecta.

// ChatsList son las conversaciones de este equipo.
func (a *API) ChatsList(req ChatListReq) (ChatList, error) {
	r, err := a.chatListRequest(req)
	if err != nil {
		return ChatList{}, err
	}
	l, err := a.d.Manage.Chats.List(a.base, r)
	if err != nil {
		return ChatList{}, userError(err)
	}
	return a.chatListOf(l), nil
}

// ChatInfo son los datos exactos de una conversación (lee su registro).
func (a *API) ChatInfo(ref ChatRef) (ChatInfo, error) {
	d, err := a.d.Manage.Chats.Info(a.base, chatRef(ref))
	if err != nil {
		return ChatInfo{}, userError(err)
	}
	return a.chatInfoOf(d), nil
}

// ChatShow es una página del chat: limit mensajes (0 = app.DefaultPage)
// desde from (1 = el primero; negativo, los últimos -from).
func (a *API) ChatShow(ref ChatRef, from, limit int) (ChatTranscript, error) {
	t, err := a.d.Manage.Chats.Show(a.base, chatRef(ref), app.TranscriptPage{From: from, Limit: limit})
	if err != nil {
		return ChatTranscript{}, userError(err)
	}
	return ChatTranscript{Chat: a.localChatOf(t.Row), Page: pageOf(t.Page), Warnings: lines(present.Warnings(t.Warnings))}, nil
}

// StartChatsRemove mueve conversaciones a la papelera, todas o ninguna, con
// la confirmación normal session_rm. Se rechaza si alguna está abierta o
// traspasada.
func (a *API) StartChatsRemove(refs []ChatRef) (string, error) {
	if len(refs) == 0 {
		return "", errors.New("elige al menos una conversación")
	}
	req := app.TrashRequest{}
	for _, r := range refs {
		req.Refs = append(req.Refs, chatRef(r))
	}
	return a.startTrash(func(ctx context.Context, c app.Confirmer) (*app.TrashResult, error) {
		return a.d.Manage.Chats.Remove(ctx, req, c)
	}), nil
}

// StartChatsPrune mueve a la papelera las de req sin usar desde hace
// req.OlderThanDays; las que no se pueden mover se quedan y se dice por qué.
func (a *API) StartChatsPrune(req ChatListReq) (string, error) {
	if req.OlderThanDays <= 0 {
		return "", errors.New("di desde hace cuántos días no se usan")
	}
	r, err := a.chatListRequest(req)
	if err != nil {
		return "", err
	}
	return a.startTrash(func(ctx context.Context, c app.Confirmer) (*app.TrashResult, error) {
		return a.d.Manage.Chats.Prune(ctx, app.PruneRequest{List: r}, c)
	}), nil
}

func (a *API) startTrash(run func(context.Context, app.Confirmer) (*app.TrashResult, error)) string {
	return a.start(func(ctx context.Context, c app.Confirmer) (outcome, error) {
		res, err := run(ctx, c)
		if err != nil {
			return outcome{}, err
		}
		ls := deskLines(present.TrashResult(res))
		if len(res.Moved) == 0 {
			ls = append(ls, present.Line{Text: "No se movió nada a la papelera."})
		}
		return outcome{lines: ls}, nil
	})
}

// ChatsTrash es la papelera de conversaciones. Mirarla no borra nada.
func (a *API) ChatsTrash() (ChatTrash, error) {
	l, err := a.d.Manage.Chats.Trash(a.base)
	if err != nil {
		return ChatTrash{}, userError(err)
	}
	return chatTrashOf(l), nil
}

// StartTrashRestore devuelve a su sitio las conversaciones de esos ids de
// papelera. No pregunta: nunca pisa nada. Si una falla, las anteriores ya
// están restauradas y se dicen.
func (a *API) StartTrashRestore(ids []string) (string, error) { return a.startRestore(ids, false) }

// StartTrashRecover es StartTrashRestore para las que están incompletas o
// chocan: devuelve lo que falta y lo que choca queda al lado, con otro nombre.
func (a *API) StartTrashRecover(ids []string) (string, error) { return a.startRestore(ids, true) }

func (a *API) startRestore(ids []string, partial bool) (string, error) {
	if len(ids) == 0 {
		return "", errors.New("elige al menos una conversación de la papelera")
	}
	ids = append([]string(nil), ids...)
	return a.start(func(ctx context.Context, _ app.Confirmer) (outcome, error) {
		var out outcome
		for _, id := range ids {
			if err := ctx.Err(); err != nil {
				return out, err
			}
			res, err := a.d.Manage.Chats.Restore(ctx, app.RestoreRequest{Ref: id, Partial: partial})
			if err != nil {
				return out, err
			}
			out.lines = append(out.lines, present.TrashRestored(res)...)
		}
		return out, nil
	}), nil
}

// StartTrashEmpty borra para siempre lo que lleva en la papelera al menos
// olderThanDays (0 = todo): confirmación de peligro trash_empty.
func (a *API) StartTrashEmpty(olderThanDays int) (string, error) {
	older, err := days(olderThanDays)
	if err != nil {
		return "", err
	}
	return a.start(func(ctx context.Context, c app.Confirmer) (outcome, error) {
		res, err := a.d.Manage.Chats.EmptyTrash(ctx, app.EmptyTrashRequest{OlderThan: older}, c)
		if err != nil {
			return outcome{}, err
		}
		return outcome{lines: orNothing(present.TrashEmptied(res))}, nil
	}), nil
}

// orNothing es ls o, si no hay ninguna, que no había nada que borrar.
func orNothing(ls present.Lines) present.Lines {
	if len(ls) == 0 {
		return present.Lines{{Text: "No había nada que borrar en la papelera."}}
	}
	return ls
}

// maxDays es la antigüedad más grande que se admite (100 años).
const maxDays = 36500

func days(n int) (time.Duration, error) {
	if n < 0 || n > maxDays {
		return 0, errors.New("el número de días no es válido")
	}
	return time.Duration(n) * 24 * time.Hour, nil
}

func chatRef(r ChatRef) app.ChatRef {
	return app.ChatRef{Tool: domain.ToolID(r.Tool), Account: r.Account, ID: r.ID}
}

func (a *API) chatListRequest(req ChatListReq) (app.ChatListRequest, error) {
	older, err := days(req.OlderThanDays)
	if err != nil {
		return app.ChatListRequest{}, err
	}
	if req.Account != "" && req.Tool == "" {
		return app.ChatListRequest{}, errors.New("elige la herramienta de la cuenta")
	}
	r := app.ChatListRequest{Target: target(req.Tool, req.Account), AllAccounts: req.Account == "", All: req.Project == "",
		Open: req.Open, Sort: app.ChatSort(req.Sort), OlderThan: older}
	if req.Project != "" {
		if r.Cwd, err = a.d.RealPath(req.Project); err != nil {
			return r, userError(err)
		}
	}
	return r, nil
}
