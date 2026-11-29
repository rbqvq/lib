package socks

import "errors"

var (
	ErrNotSOCKS = errors.New("lib/dissectors/socks: not a SOCKS packet")
)
