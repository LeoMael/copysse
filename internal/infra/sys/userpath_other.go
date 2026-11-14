//go:build !windows

package sys

import (
	"context"
	"errors"
	"os"

	"copysse/internal/app"
)

// UserPath es el PATH del usuario (app.UserPath). Fuera de Windows no hay
// un PATH persistente que copysse pueda cambiar sin tocar los archivos de
// arranque del shell: solo se comprueba el PATH de este proceso y se da la
// pista para añadirlo a mano.
type UserPath struct {
	// Getenv da el entorno (nil = os.Getenv).
	Getenv func(string) string
}

var _ app.UserPath = UserPath{}

// Contains dice si dir está en el PATH de este proceso.
func (u UserPath) Contains(dir string) (bool, error) {
	get := u.Getenv
	if get == nil {
		get = os.Getenv
	}
	return pathListContains(get("PATH"), dir, string(os.PathListSeparator), false, nil), nil
}

// CanAdd es false: en Unix solo hay pista.
func (UserPath) CanAdd() bool { return false }

// PlanAdd no está disponible fuera de Windows.
func (UserPath) PlanAdd(context.Context, string) (*app.PathPlan, error) {
	return nil, errors.New("en este sistema copysse no cambia el PATH: añádelo en el archivo de arranque de tu shell")
}

// ApplyAdd no está disponible fuera de Windows.
func (UserPath) ApplyAdd(context.Context, *app.PathPlan) (*app.PathResult, error) {
	return nil, errors.New("en este sistema copysse no cambia el PATH")
}

// Hint es la línea que el usuario puede añadir a su ~/.bashrc o ~/.zshrc.
func (UserPath) Hint(dir string) string {
	return `añade a tu ~/.bashrc o ~/.zshrc: export PATH="` + dir + `:$PATH"  (y abre una terminal nueva)`
}
