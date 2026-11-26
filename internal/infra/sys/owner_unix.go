//go:build !windows

package sys

import (
	"os"
	"syscall"
)

// ownedByMe: p (sin seguir enlaces) es de este usuario.
func ownedByMe(p string) bool {
	fi, err := os.Lstat(p)
	if err != nil {
		return false
	}
	st, ok := fi.Sys().(*syscall.Stat_t)
	return ok && int(st.Uid) == os.Geteuid()
}
