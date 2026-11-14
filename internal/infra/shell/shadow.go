package shell

import (
	"fmt"
	"os/exec"
)

// ShadowWarning avisa si la función cmd taparía un ejecutable del PATH que no
// es el de su propia herramienta (bin). Devuelve "" si no hay problema.
func ShadowWarning(cmd, bin string) string { return shadowWarning(cmd, bin, nil) }

// shadowWarning es ShadowWarning sin contar los lanzadores de copysse (own
// dice si un ejecutable es uno de ellos: el lanzador de la propia cuenta no
// es otro programa).
func shadowWarning(cmd, bin string, own func(string) bool) string {
	if cmd == bin {
		return ""
	}
	p, err := exec.LookPath(cmd)
	if err != nil || (own != nil && own(p)) {
		return ""
	}
	return fmt.Sprintf("la función %s tapará el ejecutable %s", cmd, p)
}
