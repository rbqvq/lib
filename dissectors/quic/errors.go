package quic

import "errors"

var (
	ErrNotQUIC          = errors.New("lib/dissectors/quic: not a QUIC packet")
	ErrNotInitialPacket = errors.New("lib/dissectors/quic: not a QUIC initial packet")
)
