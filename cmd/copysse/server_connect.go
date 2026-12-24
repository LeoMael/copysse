package main

import (
	"context"
	"errors"
	"flag"

	"copysse/internal/app"
	"copysse/internal/domain"
	"copysse/internal/present"
	"copysse/internal/present/jsonv1"
)

// connectFlags son las opciones de las órdenes que conectan por primera vez.
type connectFlags struct {
	password bool
	hostKey  string
}

func addConnectFlags(fs *flag.FlagSet) *connectFlags {
	f := &connectFlags{}
	fs.BoolVar(&f.password, "password-stdin", false, "entrar con la contraseña que llega por la entrada estándar (no se guarda)")
	fs.StringVar(&f.hostKey, "host-key", "", "huella SHA256:… que ya comprobaste de un servidor nuevo")
	return f
}

// options las traduce; la contraseña se lee como las frases, de la entrada.
func (f *connectFlags) options(hf *hubFlags) app.ConnectOptions {
	hf.passStdin = hf.passStdin || f.password
	return app.ConnectOptions{Password: f.password, HostKey: f.hostKey}
}

func (c *cli) cmdServerAdd(ctx context.Context, args []string) error {
	fs := c.newFlags("server add")
	srv := domain.Server{}
	fs.StringVar(&srv.HubDir, "hub-dir", "", "carpeta del almacén en el servidor (por defecto ~/.copysse-hub)")
	fs.StringVar(&srv.Bin, "bin", "", "ruta de copysse en el servidor (para pasar el trabajo)")
	fs.StringVar(&srv.Identity, "identity", "", "llave privada ssh de este equipo para el servidor")
	fs.IntVar(&srv.Port, "port", 0, "puerto de ssh (por defecto el de ~/.ssh/config o 22)")
	fs.BoolVar(&srv.Default, "default", false, "fijarlo: se usa siempre que no se indique --server")
	fs.StringVar(&srv.Team, "team", "", "DESTINO es el usuario de ese grupo (copysse-EQUIPO@host)")
	cf, hf := addConnectFlags(fs), addHubFlags(fs, false)
	pos, err := parse(fs, args)
	if err != nil {
		return c.optionErr("server add", args, err)
	}
	if len(pos) != 2 {
		return c.optionErr("server add", args, errors.New("uso: copysse server add NOMBRE usuario@host"))
	}
	srv.Name, srv.Target = pos[0], pos[1]
	req := app.ServerAddRequest{Server: srv, OpenPersonal: hf.passStdin && srv.Team == ""}
	req.ConnectOptions = cf.options(hf)
	return c.hubRun(ctx, "server add", hf, func(e *env, g *app.ConfirmGate) (*hubOutput, error) {
		res, err := e.servers.Add(ctx, req, g)
		if err != nil {
			return nil, err
		}
		return &hubOutput{data: jsonv1.ServerAdd(res), lines: append(present.ServerAddResult(res), present.ServerAddNext(res)...)}, nil
	})
}

func (c *cli) cmdServerUse(ctx context.Context, args []string) error {
	fs := c.newFlags("server use")
	req := app.ServerUseRequest{}
	fs.BoolVar(&req.NoConnect, "no-connect", false, "solo recordarlo, sin conectar")
	pin := fs.Bool("default", false, "fijarlo: se usa siempre que no se indique --server")
	unpin := fs.Bool("no-default", false, "que ninguno quede fijado")
	cf, hf := addConnectFlags(fs), addHubFlags(fs, false)
	pos, err := parse(fs, args)
	if err == nil && *pin && *unpin {
		err = errors.New("--default y --no-default no van juntos")
	}
	if err != nil {
		return c.optionErr("server use", args, err)
	}
	if req.Name, err = onePositional(pos, "uso: copysse server use NOMBRE"); err != nil {
		return c.optionErr("server use", args, err)
	}
	if *pin || *unpin {
		req.Pin = pin
	}
	req.ConnectOptions = cf.options(hf)
	return c.hubRun(ctx, "server use", hf, func(e *env, g *app.ConfirmGate) (*hubOutput, error) {
		res, err := e.servers.Use(ctx, req, g)
		if err != nil {
			return nil, err
		}
		out := &hubOutput{data: jsonv1.ServerUse(res), lines: present.ServerUseResult(res)}
		if res.Pinned != "" {
			out.warnings = jsonv1.Warnings([]domain.Warning{present.PinnedWarning(res)})
		}
		return out, nil
	})
}

func (c *cli) cmdServerInstallKey(ctx context.Context, args []string) error {
	fs := c.newFlags("server install-key")
	req := app.ServerInstallKeyRequest{}
	fs.StringVar(&req.KeyPath, "key", "", "llave ssh de este equipo (por defecto ~/.ssh/copysse_ed25519 o la de ssh)")
	cf, hf := addConnectFlags(fs), addHubFlags(fs, false)
	pos, err := parse(fs, args)
	if err != nil {
		return c.optionErr("server install-key", args, err)
	}
	if req.Name, err = onePositional(pos, "uso: copysse server install-key NOMBRE"); err != nil {
		return c.optionErr("server install-key", args, err)
	}
	req.ConnectOptions = cf.options(hf)
	return c.hubRun(ctx, "server install-key", hf, func(e *env, g *app.ConfirmGate) (*hubOutput, error) {
		res, err := e.servers.InstallKey(ctx, req, g)
		if err != nil {
			return nil, err
		}
		return &hubOutput{data: jsonv1.ServerInstallKey(res), lines: present.InstallKeyResult(res)}, nil
	})
}

func (c *cli) cmdServerDisconnect(ctx context.Context, args []string) error {
	fs := c.newFlags("server disconnect")
	hf := addHubFlags(fs, false)
	pos, err := parse(fs, args)
	if err == nil && len(pos) > 1 {
		err = errors.New("uso: copysse server disconnect [NOMBRE]")
	}
	if err != nil {
		return c.optionErr("server disconnect", args, err)
	}
	name := ""
	if len(pos) == 1 {
		name = pos[0]
	}
	return c.hubRun(ctx, "server disconnect", hf, func(e *env, _ *app.ConfirmGate) (*hubOutput, error) {
		res, err := e.servers.Disconnect(ctx, name)
		if err != nil {
			return nil, err
		}
		return &hubOutput{data: jsonv1.ServerDisconnect(res), lines: present.ServerDisconnectResult(res)}, nil
	})
}

func (c *cli) cmdServerForget(ctx context.Context, args []string) error {
	fs := c.newFlags("server forget")
	req := app.ServerForgetRequest{}
	fs.StringVar(&req.Keys, "keys", "", "las llaves de sus workspaces en este equipo: keep (conservarlas) o remove (borrarlas)")
	hf := addHubFlags(fs, false)
	pos, err := parse(fs, args)
	if err != nil {
		return c.optionErr("server forget", args, err)
	}
	if req.Name, err = onePositional(pos, "uso: copysse server forget NOMBRE"); err != nil {
		return c.optionErr("server forget", args, err)
	}
	return c.hubRun(ctx, "server forget", hf, func(e *env, g *app.ConfirmGate) (*hubOutput, error) {
		res, err := e.servers.Forget(ctx, req, g)
		if err != nil {
			return nil, err
		}
		return &hubOutput{data: jsonv1.ServerForget(res), lines: present.ServerForgetResult(res)}, nil
	})
}

func (c *cli) cmdServerKeys(ctx context.Context, args []string) error {
	hf, err := c.onlyHubFlags("server keys", args)
	if err != nil {
		return err
	}
	return c.hubRun(ctx, "server keys", hf, func(e *env, _ *app.ConfirmGate) (*hubOutput, error) {
		res, err := e.servers.LocalKeys(ctx)
		if err != nil {
			return nil, err
		}
		return &hubOutput{data: jsonv1.ServerKeys(res), lines: present.LocalKeys(res)}, nil
	})
}

func (c *cli) cmdServerSSHHosts(ctx context.Context, args []string) error {
	hf, err := c.onlyHubFlags("server ssh-hosts", args)
	if err != nil {
		return err
	}
	return c.hubRun(ctx, "server ssh-hosts", hf, func(e *env, _ *app.ConfirmGate) (*hubOutput, error) {
		list, err := e.servers.SSHHosts(ctx)
		if err != nil {
			return nil, err
		}
		return &hubOutput{data: jsonv1.SSHHosts(list), lines: present.SSHHosts(list)}, nil
	})
}

// onlyHubFlags lee una orden que no lleva nada más que las opciones comunes.
func (c *cli) onlyHubFlags(name string, args []string) (*hubFlags, error) {
	fs := c.newFlags(name)
	hf := addHubFlags(fs, false)
	pos, err := parse(fs, args)
	if err == nil && len(pos) > 0 {
		err = errors.New("uso: copysse " + name + " [--json]")
	}
	if err != nil {
		return nil, c.optionErr(name, args, err)
	}
	return hf, nil
}
