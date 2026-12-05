// Copyright 2017 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build aix || darwin || linux || netbsd

package socket

import (
	"encoding/binary"
	"errors"
	"net"
	"runtime"
	_ "unsafe"

	"gitlab.com/CoiaPrant/lib/net/netip"
	"gitlab.com/CoiaPrant/lib/net/reuseaddr"
	"golang.org/x/sys/unix"
)

func parseInetAddr(b []byte, network string) (net.Addr, error) {
	if len(b) < 2 {
		return nil, errors.New("invalid address")
	}
	var af int
	switch runtime.GOOS {
	case "android", "illumos", "linux", "solaris", "windows":
		af = int(binary.NativeEndian.Uint16(b[:2]))
	default:
		af = int(b[1])
	}

	var ip netip.Addr
	var ifindex uint32
	switch af {
	case unix.AF_INET:
		if len(b) < unix.SizeofSockaddrInet4 {
			return nil, errors.New("short address")
		}

		ip, _ = netip.AddrFromSlice(b[4:8])
	case unix.AF_INET6:
		if len(b) < unix.SizeofSockaddrInet6 {
			return nil, errors.New("short address")
		}

		ip, _ = netip.AddrFromSlice(b[8:24])
		ifindex = binary.NativeEndian.Uint32(b[24:28])
	default:
		return nil, errors.New("unsupported address family")
	}

	switch network {
	case "tcp", "tcp4", "tcp6":
		return reuseaddr.ResolveTCPAddr(netip.AddrInterfaceFrom(ip, ifindex), binary.BigEndian.Uint16(b[2:4])), nil
	case "udp", "udp4", "udp6":
		return reuseaddr.ResolveUDPAddr(netip.AddrInterfaceFrom(ip, ifindex), binary.BigEndian.Uint16(b[2:4])), nil
	default:
		return reuseaddr.ResolveIPAddr(netip.AddrInterfaceFrom(ip, ifindex)), nil
	}
}

//go:linkname marshalInetAddr golang.org/x/net/internal/socket.marshalInetAddr
func marshalInetAddr(a net.Addr, b []byte) int
