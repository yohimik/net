//go:build linux && !baremetal && !nintendoswitch && !wasm_unknown && !tinygo.wasm

package net

import "syscall"

func hostSocket(domain, stype, protocol int) (int, error) {
	return syscall.Socket(domain, stype|syscall.SOCK_CLOEXEC, protocol)
}

func hostAccept(fd int) (int, syscall.Sockaddr, error) {
	return syscall.Accept4(fd, syscall.SOCK_CLOEXEC)
}

// setSockDefaults applies the socket options the host netdev wants on every
// socket it hands out. On linux that is only SO_REUSEADDR on stream sockets,
// which allows a quick rebind of a listening socket (e.g. restarting a server)
// and matches the standard library's behaviour. On an already-connected socket
// — the one accept returns — the option has no effect.
//
// This is deliberately the same set of options the netdev applied before the
// darwin split; the darwin file is where the list grows.
func setSockDefaults(fd int, stype int) {
	if stype == syscall.SOCK_STREAM {
		syscall.SetsockoptInt(fd, syscall.SOL_SOCKET, syscall.SO_REUSEADDR, 1)
	}
}
