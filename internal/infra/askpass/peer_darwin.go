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
		if cr, err := unix.GetsockoptXucred(fd, unix.SOL_LOCAL, unix.LOCAL_PEERCRED); err == nil {
			uid, ok = int(cr.Uid), true
		}
	})
	return ok && uid == os.Getuid()
}
