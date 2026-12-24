//go:build !linux && !darwin

package askpass

import "net"

// samePeer: aquí protegen la ACL de la carpeta y el token.
func samePeer(net.Conn) bool { return true }
