//go:build !windows

package utils

import "syscall"

// errConnRefused is the error the OS reports when the peer rejects a TCP connection.
var errConnRefused error = syscall.ECONNREFUSED
