package askpass

import (
	"net"
	"os"

	"golang.org/x/sys/unix"
)

// samePeer: el otro extremo es de este mismo usuario.
func samePeer(c net.Conn) bool {
	uid, ok := -1, false
	control(c, func(fd int) {
		if cr, err := unix.GetsockoptUcred(fd, unix.SOL_SOCKET, unix.SO_PEERCRED); err == nil {
			uid, ok = int(cr.Uid), true
		}
	})
	return ok && uid == os.Getuid()
}
