//go:build !windows

package extstore

import "syscall"

var errCrossDevice error = syscall.EXDEV
