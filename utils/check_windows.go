//go:build windows

package utils

import "golang.org/x/sys/windows"

// errConnRefused is the error the OS reports when the peer rejects a TCP connection.
// Winsock uses its own code; syscall.ECONNREFUSED never matches on Windows.
var errConnRefused error = windows.WSAECONNREFUSED
