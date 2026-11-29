package tls

import "errors"

var (
	ErrNotTLS = errors.New("lib/dissectors/tls: not a TLS packet")
	ErrDecode = errors.New("lib/dissectors/tls: decode error")
)
