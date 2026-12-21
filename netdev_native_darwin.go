//go:build darwin && !baremetal && !nintendoswitch && !wasm_unknown && !tinygo.wasm

package net

import "syscall"

func hostSocket(domain, stype, protocol int) (int, error) {
	return syscall.Socket(domain, stype, protocol)
}

func hostAccept(fd int) (int, syscall.Sockaddr, error) {
	return syscall.Accept(fd)
}

// setSockDefaults applies the socket options the host netdev wants on every
// socket it hands out.
//
// SO_REUSEADDR, as on linux, allows a quick rebind of a listening socket. The
// darwin-only part is SO_NOSIGPIPE: BSD sockets raise SIGPIPE when a write
// lands on a connection the peer has closed, and darwin has no MSG_NOSIGNAL
// flag to suppress it per-write. Without this option a peer hanging up
// mid-response kills the process instead of returning EPIPE from Send.
func setSockDefaults(fd int, stype int) {
	if stype == syscall.SOCK_STREAM {
		syscall.SetsockoptInt(fd, syscall.SOL_SOCKET, syscall.SO_REUSEADDR, 1)
	}
	syscall.SetsockoptInt(fd, syscall.SOL_SOCKET, syscall.SO_NOSIGPIPE, 1)
}
