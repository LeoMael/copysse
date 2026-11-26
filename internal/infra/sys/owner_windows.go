//go:build windows

package sys

import "os"

// ownedByMe: en Windows la carpeta temporal es de cada usuario (%TEMP%); basta
// con que p exista y no sea un enlace.
func ownedByMe(p string) bool {
	fi, err := os.Lstat(p)
	return err == nil && fi.Mode()&os.ModeSymlink == 0
}
