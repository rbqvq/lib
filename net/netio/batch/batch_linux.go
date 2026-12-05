package batch

import (
	"errors"
	"net"

	"gitlab.com/CoiaPrant/lib/net/netio/batch/internal/socket"
)

func newPacketConn(conn net.PacketConn) (Conn, error) {
	switch conn.(type) {
	case udpConn:
	case ipConn:
	default:
		return nil, errors.ErrUnsupported
	}

	return socket.NewPacketConn(conn), nil
}
