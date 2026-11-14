package app

import (
	"fmt"
	"strings"
)

// dep es una dependencia obligatoria de un caso de uso, con su nombre para
// el error.
type dep struct {
	name string
	set  bool
}

// has crea un dep: set indica si la dependencia está puesta.
func has(name string, set bool) dep { return dep{name: name, set: set} }

// requireDeps devuelve ErrMisconfig con las dependencias que faltan al
// construir svc (nil si están todas).
func requireDeps(svc string, ds ...dep) error {
	var missing []string
	for _, d := range ds {
		if !d.set {
			missing = append(missing, d.name)
		}
	}
	if len(missing) == 0 {
		return nil
	}
	return fmt.Errorf("%w: a %s le falta %s", ErrMisconfig, svc, strings.Join(missing, ", "))
}
