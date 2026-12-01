package main

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"copysse/internal/app"
	"copysse/internal/present"
	"copysse/internal/present/jsonv1"
)

// deviceHelp es la ayuda de `copysse device`.
const deviceHelp = `copysse device — el nombre fijo de este equipo

Es con el que se declara en lo que sube al servidor. Se guarda la primera vez (el nombre
del equipo; si es uno de fábrica, como «fedora», con un trozo del id: «fedora-1a2b») con un
id aleatorio, y no cambia aunque cambie la red.

Uso:
  copysse device [--json]
  copysse device rename NOMBRE [--json]
      El nombre de antes queda apuntado aquí como alias, para reconocer lo tuyo (uno de
      fábrica, solo si consta en un grupo de este equipo). Lo ya subido no cambia. Con --share o en un grupo, los archivos de las conversaciones
      siguen sin llevarlo.
`

// cmdDevice es `copysse device` y `copysse device rename NOMBRE`.
func (c *cli) cmdDevice(ctx context.Context, args []string) error {
	if len(args) > 0 && isHelp(args[0]) {
		fmt.Fprint(c.out, deviceHelp)
		return nil
	}
	if len(args) > 0 && args[0] == "rename" {
		return c.cmdDeviceRename(ctx, args[1:])
	}
	fs := c.newFlags("device")
	hf := &hubFlags{}
	fs.BoolVar(&hf.json, "json", false, "un solo objeto JSON en stdout")
	pos, err := parse(fs, args)
	if err == nil && len(pos) != 0 {
		err = fmt.Errorf("acción desconocida: device %s (mira «copysse device help»)", pos[0])
	}
	if err != nil {
		return c.optionErr("device", args, err)
	}
	return c.hubRun(ctx, "device", hf, func(e *env, _ *app.ConfirmGate) (*hubOutput, error) {
		d, err := e.devices.Show(ctx)
		if err != nil {
			return nil, err
		}
		return &hubOutput{data: jsonv1.Device(d, ""), lines: present.DeviceLines(d, "")}, nil
	})
}

func (c *cli) cmdDeviceRename(ctx context.Context, args []string) error {
	fs := c.newFlags("device rename")
	hf := &hubFlags{}
	fs.BoolVar(&hf.json, "json", false, "un solo objeto JSON en stdout")
	pos, err := parse(fs, args)
	if err == nil && len(pos) == 0 {
		err = errors.New("uso: copysse device rename NOMBRE")
	}
	if err != nil {
		return c.optionErr("device rename", args, err)
	}
	return c.hubRun(ctx, "device rename", hf, func(e *env, _ *app.ConfirmGate) (*hubOutput, error) {
		res, err := e.devices.Rename(ctx, strings.Join(pos, " "))
		if err != nil {
			return nil, err
		}
		return &hubOutput{data: jsonv1.Device(res.Device, res.Previous), lines: present.DeviceLines(res.Device, res.Previous)}, nil
	})
}
