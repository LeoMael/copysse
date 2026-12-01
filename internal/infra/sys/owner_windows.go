//go:build windows

package sys

import "os"

// OwnedByMe: en Windows la carpeta temporal es de cada usuario (%TEMP%); basta
// con que p exista y no sea un enlace.
func OwnedByMe(p string) bool {
	fi, err := os.Lstat(p)
	return err == nil && fi.Mode()&os.ModeSymlink == 0
}
