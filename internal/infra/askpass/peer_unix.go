//go:build linux || darwin

package askpass

import (
	"net"
	"syscall"
)

// control ejecuta fn con el descriptor de c.
func control(c net.Conn, fn func(fd int)) {
	sc, ok := c.(syscall.Conn)
	if !ok {
		return
	}
	raw, err := sc.SyscallConn()
	if err != nil {
		return
	}
	_ = raw.Control(func(fd uintptr) { fn(int(fd)) })
}
