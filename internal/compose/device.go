package compose

import (
	"context"
	"os/user"
	"path/filepath"

	"copysse/internal/app"
	"copysse/internal/domain"
	"copysse/internal/infra/device"
	"copysse/internal/infra/hubstate"
)

// devices guarda la identidad fija de este equipo.
func devices() app.DeviceStore { return device.Store{Known: hubstate.Store{}.OwnDevices} }

// thisDevice es la identidad de este equipo. Si no se puede leer o guardar
// (carpeta de solo lectura, archivo dañado), el nombre de siempre sin guardar
// nada y con el motivo (Problem, que se avisa al subir): no impide trabajar.
func thisDevice() domain.Device {
	d, err := devices().Device(context.Background())
	if err != nil {
		return domain.Device{Name: domain.CleanDeviceName(hostname()), Problem: err.Error()}
	}
	return d
}

func deviceName() string { return thisDevice().Name }

// me es quien sube: el usuario y el nombre fijo de este equipo (declarados).
func me() domain.Member {
	name := "yo"
	if u, err := user.Current(); err == nil && u.Username != "" {
		name = filepath.Base(u.Username)
	}
	return domain.Member{Name: name, Device: deviceName()}
}
