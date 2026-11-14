package shell

import (
	"fmt"
	"os/exec"
)

// ShadowWarning avisa si la función cmd taparía un ejecutable del PATH que no
// es el de su propia herramienta (bin). Devuelve "" si no hay problema.
func ShadowWarning(cmd, bin string) string {
	if cmd == bin {
		return ""
	}
	if p, err := exec.LookPath(cmd); err == nil {
		return fmt.Sprintf("la función %s tapará el ejecutable %s", cmd, p)
	}
	return ""
}
