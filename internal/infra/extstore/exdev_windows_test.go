package extstore

import "syscall"

var errCrossDevice error = syscall.Errno(17) // ERROR_NOT_SAME_DEVICE
