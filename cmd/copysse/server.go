package main

import (
	"context"
	"errors"
	"fmt"

	"copysse/internal/app"
	"copysse/internal/domain"
	"copysse/internal/present"
	"copysse/internal/present/jsonv1"
)

// serverActions son las acciones de `copysse server`.
var serverActions = map[string]func(*cli, context.Context, []string) error{
	"add":   (*cli).cmdServerAdd,
	"setup": (*cli).cmdServerSetup,
	"ls":    (*cli).cmdServerList,
	"rm":    (*cli).cmdServerRemove,
	"check": (*cli).cmdServerCheck,
	"key":   (*cli).cmdServerKey,
	"show":  (*cli).cmdServerShow,
	"chat":  (*cli).cmdServerChat,
	// Lo que hay abierto allí y las cuentas subidas (server_session.go y
	// server_account.go).
	"sessions": (*cli).cmdServerSessions,
	"session":  (*cli).cmdServerSession,
	"account":  (*cli).cmdServerAccount,
}

func (c *cli) cmdServer(ctx context.Context, args []string) error {
	if len(args) == 0 || isHelp(args[0]) {
		fmt.Fprint(c.out, serverHelp)
		return nil
	}
	act, ok := serverActions[args[0]]
	if !ok {
		return c.optionErr("server", args, fmt.Errorf("acción desconocida: server %s (mira «copysse server help»)", args[0]))
	}
	return act(c, ctx, args[1:])
}

func (c *cli) cmdServerAdd(ctx context.Context, args []string) error {
	fs := c.newFlags("server add")
	srv := domain.Server{}
	fs.StringVar(&srv.HubDir, "hub-dir", "", "carpeta del almacén en el servidor (por defecto ~/.copysse-hub)")
	fs.StringVar(&srv.Bin, "bin", "", "ruta de copysse en el servidor (para pasar el trabajo)")
	fs.StringVar(&srv.Identity, "identity", "", "llave privada ssh de este equipo para el servidor")
	fs.BoolVar(&srv.Default, "default", false, "usarlo cuando no se indique --server")
	fs.StringVar(&srv.Team, "team", "", "DESTINO es el usuario de ese grupo (copysse-EQUIPO@host)")
	hf := addHubFlags(fs, false)
	pos, err := parse(fs, args)
	if err != nil {
		return c.optionErr("server add", args, err)
	}
	if len(pos) != 2 {
		return c.optionErr("server add", args, errors.New("uso: copysse server add NOMBRE usuario@host"))
	}
	srv.Name, srv.Target = pos[0], pos[1]
	return c.hubRun(ctx, "server add", hf, func(e *env, _ *app.ConfirmGate) (*hubOutput, error) {
		res, err := e.servers.Add(ctx, app.ServerAddRequest{Server: srv})
		if err != nil {
			return nil, err
		}
		return &hubOutput{data: jsonv1.ServerAdd(res), lines: present.ServerAddResult(res)}, nil
	})
}

func (c *cli) cmdServerSetup(ctx context.Context, args []string) error {
	fs := c.newFlags("server setup")
	req := app.ServerSetupRequest{}
	fs.StringVar(&req.User, "user", app.DefaultServerUser, "usuario dedicado que se crea en el servidor")
	fs.StringVar(&req.Name, "name", "", "nombre del servidor en copysse (por defecto el del equipo)")
	fs.StringVar(&req.KeyPath, "key", "", "llave ssh de este equipo (por defecto ~/.ssh/copysse_ed25519 o la de ssh)")
	fs.StringVar(&req.HubDir, "hub-dir", "", "carpeta del almacén dentro de la del usuario (por defecto ~/.copysse-hub)")
	fs.BoolVar(&req.Default, "default", false, "usarlo cuando no se indique --server")
	fs.BoolVar(&req.Adopt, "adopt", false, "usar una cuenta que ya existe y no creó copysse (peligro: --accept adopt_user)")
	fs.StringVar(&req.Team, "team", "", "preparar el usuario de este grupo (copysse-EQUIPO) en lugar del personal")
	fs.StringVar(&req.Member, "member", "", "con --team: nombre del miembro de la llave (por defecto tu usuario)")
	fs.StringVar(&req.MemberKey, "member-key", "", "con --team: llave pública de OTRO miembro (no registra este equipo)")
	fs.StringVar(&req.RemoveMember, "remove-member", "", "con --team: quitar la llave de ese miembro")
	fs.StringVar(&req.MaxStore, "max-store", "", "con --team: tope del almacén del grupo (p. ej. 10G o 500M; 0 = sin tope; "+
		"por defecto el que tenga o 10G)")
	list := fs.Bool("list-members", false, "con --team: listar las llaves del grupo (los nombres de --remove-member), sin cambiar nada")
	hf := addHubFlags(fs, false)
	pos, err := parse(fs, args)
	if err != nil {
		return c.optionErr("server setup", args, err)
	}
	if req.Admin, err = onePositional(pos, "uso: copysse server setup ADMIN@HOST"); err != nil {
		return c.optionErr("server setup", args, err)
	}
	if *list {
		return c.serverMembers(ctx, req, hf)
	}
	return c.hubRun(ctx, "server setup", hf, func(e *env, g *app.ConfirmGate) (*hubOutput, error) {
		res, err := e.servers.Setup(ctx, req, g)
		if err != nil {
			return nil, err
		}
		return &hubOutput{data: jsonv1.ServerSetup(res), warnings: jsonv1.Warnings(res.Warnings),
			lines: present.ServerSetupResult(res)}, nil
	})
}

// serverMembers es `server setup ADMIN@HOST --team G --list-members`.
func (c *cli) serverMembers(ctx context.Context, req app.ServerSetupRequest, hf *hubFlags) error {
	return c.hubRun(ctx, "server setup", hf, func(e *env, _ *app.ConfirmGate) (*hubOutput, error) {
		res, err := e.servers.ListTeamMembers(ctx, req)
		if err != nil {
			return nil, err
		}
		return &hubOutput{data: jsonv1.ServerMembers(res), lines: present.TeamMembersCLI(res)}, nil
	})
}

func (c *cli) cmdServerList(ctx context.Context, args []string) error {
	fs := c.newFlags("server ls")
	accounts := fs.Bool("accounts", false, "registro de entregas de cuenta del espacio personal (se conecta)")
	hf := addHubFlags(fs, true)
	if _, err := parse(fs, args); err != nil {
		return c.optionErr("server ls", args, err)
	}
	return c.hubRun(ctx, "server ls", hf, func(e *env, _ *app.ConfirmGate) (*hubOutput, error) {
		if *accounts {
			return deliveries(ctx, e, hf)
		}
		list, err := e.servers.List(ctx)
		if err != nil {
			return nil, err
		}
		return &hubOutput{data: jsonv1.ServerList(list), lines: present.ServerList(list)}, nil
	})
}

func (c *cli) cmdServerRemove(ctx context.Context, args []string) error {
	fs := c.newFlags("server rm")
	purge := fs.Bool("purge", false, "borrar también el almacén del servidor (peligro: --accept purge)")
	hf := addHubFlags(fs, false)
	pos, err := parse(fs, args)
	if err != nil {
		return c.optionErr("server rm", args, err)
	}
	name, err := onePositional(pos, "uso: copysse server rm NOMBRE")
	if err != nil {
		return c.optionErr("server rm", args, err)
	}
	return c.hubRun(ctx, "server rm", hf, func(e *env, g *app.ConfirmGate) (*hubOutput, error) {
		res, err := e.servers.Remove(ctx, name, *purge, g)
		if err != nil {
			return nil, err
		}
		return &hubOutput{data: jsonv1.ServerRemove(res), lines: present.ServerRemoveResult(res)}, nil
	})
}

func (c *cli) cmdServerCheck(ctx context.Context, args []string) error {
	fs := c.newFlags("server check")
	install := fs.Bool("install-copysse", false, "subir este copysse al servidor si falta, es más antiguo o no se puede saber (guarda copia del que haya)")
	hf := addHubFlags(fs, false)
	pos, err := parse(fs, args)
	if err != nil {
		return c.optionErr("server check", args, err)
	}
	if len(pos) > 1 {
		return c.optionErr("server check", args, errors.New("uso: copysse server check [NOMBRE] [--install-copysse]"))
	}
	name := ""
	if len(pos) == 1 {
		name = pos[0]
	}
	return c.hubRun(ctx, "server check", hf, func(e *env, g *app.ConfirmGate) (*hubOutput, error) {
		installed := ""
		if *install {
			if installed, err = e.servers.InstallCopysse(ctx, name, g); err != nil {
				return nil, err
			}
		}
		res, err := e.servers.Check(ctx, name, g)
		if err != nil {
			return nil, err
		}
		res.Installed = installed
		return &hubOutput{data: jsonv1.ServerCheck(res), lines: present.ServerChecks(res)}, nil
	})
}

// cmdServerKey muestra la llave pública ssh que usaría copysse en este
// equipo (la que un miembro pasa al administrador del grupo) y, con
// --create, crea la dedicada si no hay ninguna. --dedicated pide siempre la
// dedicada (y la crea si falta), aunque haya otras.
func (c *cli) cmdServerKey(ctx context.Context, args []string) error {
	fs := c.newFlags("server key")
	req := app.ServerKeyRequest{}
	fs.StringVar(&req.KeyPath, "key", "", "llave ssh de este equipo (por defecto ~/.ssh/copysse_ed25519 o la de ssh)")
	fs.BoolVar(&req.Create, "create", false, "si no hay ninguna, crear ~/.ssh/copysse_ed25519 (confirmación create_key)")
	fs.BoolVar(&req.Dedicated, "dedicated", false, "siempre ~/.ssh/copysse_ed25519, aunque haya otras; la crea si falta")
	hf := addHubFlags(fs, false)
	pos, err := parse(fs, args)
	if err != nil {
		return c.optionErr("server key", args, err)
	}
	if len(pos) != 0 {
		return c.optionErr("server key", args, errors.New("uso: copysse server key [--dedicated | --create | --key RUTA]"))
	}
	req.Create = req.Create || req.Dedicated
	return c.hubRun(ctx, "server key", hf, func(e *env, g *app.ConfirmGate) (*hubOutput, error) {
		res, err := e.servers.Key(ctx, req, g)
		if err != nil {
			return nil, err
		}
		return &hubOutput{data: jsonv1.ServerKey(res), lines: present.ServerKeyResult(res)}, nil
	})
}
