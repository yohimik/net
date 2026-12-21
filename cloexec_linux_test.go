//go:build !baremetal && !nintendoswitch && !wasm_unknown && !tinygo.wasm

package net

import (
	"syscall"
	"testing"
)

func TestSocketCloseOnExec(t *testing.T) {
	check := func(name string, fd int) {
		t.Helper()
		flags, _, errno := syscall.Syscall(syscall.SYS_FCNTL, uintptr(fd), syscall.F_GETFD, 0)
		if errno != 0 {
			t.Fatalf("%s F_GETFD: %v", name, errno)
		}
		if flags&syscall.FD_CLOEXEC == 0 {
			t.Errorf("%s is missing FD_CLOEXEC", name)
		}
	}

	l, err := Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	check("listener", l.(*listener).fd)

	client, err := Dial("tcp4", l.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()
	check("dialed socket", client.(*TCPConn).fd)

	server, err := l.Accept()
	if err != nil {
		t.Fatal(err)
	}
	defer server.Close()
	check("accepted socket", server.(*TCPConn).fd)

	fd, err := netdev.Socket(syscall.AF_INET, syscall.SOCK_DGRAM, syscall.IPPROTO_UDP)
	if err != nil {
		t.Fatal(err)
	}
	defer netdev.Close(fd)
	check("UDP socket", fd)
}
