/* SPDX-License-Identifier: MIT
 *
 * Copyright (C) 2017-2023 WireGuard LLC. All Rights Reserved.
 */

package ipc

import (
	"net"

	"github.com/tailscale/wireguard-go/ipc/namedpipe"
	"golang.org/x/sys/windows"
)

// TODO: replace these with actual standard windows error numbers from the win package
const (
	IpcErrorIO        = -int64(5)
	IpcErrorProtocol  = -int64(71)
	IpcErrorInvalid   = -int64(22)
	IpcErrorPortInUse = -int64(98)
	IpcErrorUnknown   = -int64(55)
)

type UAPIListener struct {
	listener net.Listener // unix socket listener
	connNew  chan net.Conn
	connErr  chan error
	kqueueFd int
	keventFd int
}

func (l *UAPIListener) Accept() (net.Conn, error) {
	for {
		select {
		case conn := <-l.connNew:
			return conn, nil

		case err := <-l.connErr:
			return nil, err
		}
	}
}

func (l *UAPIListener) Close() error {
	return l.listener.Close()
}

func (l *UAPIListener) Addr() net.Addr {
	return l.listener.Addr()
}

var UAPISecurityDescriptor *windows.SECURITY_DESCRIPTOR

func init() {
	// go98-patch(2/3): the SDDL string -> SECURITY_DESCRIPTOR conversion is
	// NT-only. MSDN lists ConvertStringSecurityDescriptorToSecurityDescriptor
	// as "Minimum supported client: Windows XP"; Geoff Chappell's ADVAPI32
	// export study (which covers Win98 original, 98SE and Me) lists both the A
	// and W entry points as "5.0 and higher". So on Win9x the W export is
	// absent, and x/sys/windows' LazyProc.Addr() *panics* on a missing
	// procedure rather than returning an error -- which would kill the process
	// during package init, before main(), over a value that only UAPIListen
	// below needs. Probe with Find() (which returns an error instead of
	// panicking) and leave the descriptor nil when the API is not there:
	// UAPIListen is the named-pipe control server, which tsnet never starts
	// (it talks to the embedded backend in-process via safesocket).
	// On NT-class Windows nothing changes.
	probe := windows.NewLazySystemDLL("advapi32.dll").NewProc("ConvertStringSecurityDescriptorToSecurityDescriptorW")
	if err := probe.Find(); err != nil {
		UAPISecurityDescriptor = nil
		return
	}
	var err error
	UAPISecurityDescriptor, err = windows.SecurityDescriptorFromString("O:SYD:P(A;;GA;;;SY)(A;;GA;;;BA)S:(ML;;NWNRNX;;;HI)")
	if err != nil {
		// go98-patch (g98#101): Win2K HAS the export but rejects the SDDL
		// string — the mandatory-label SACL is Vista-era syntax (measured
		// 2026-12-18 on the Win2K guest: this init panicked with "The specified
		// datatype is invalid", killing any binary importing ipc before main).
		// nil is the documented fallback: namedpipe uses the RtlDefaultNpAcl
		// default when no descriptor is set — the same path Win9x takes.
		UAPISecurityDescriptor = nil
	}
}

func UAPIListen(name string) (net.Listener, error) {
	listener, err := (&namedpipe.ListenConfig{
		SecurityDescriptor: UAPISecurityDescriptor,
	}).Listen(`\\.\pipe\ProtectedPrefix\Administrators\WireGuard\` + name)
	if err != nil {
		return nil, err
	}

	uapi := &UAPIListener{
		listener: listener,
		connNew:  make(chan net.Conn, 1),
		connErr:  make(chan error, 1),
	}

	go func(l *UAPIListener) {
		for {
			conn, err := l.listener.Accept()
			if err != nil {
				l.connErr <- err
				break
			}
			l.connNew <- conn
		}
	}(uapi)

	return uapi, nil
}
