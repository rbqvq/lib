package frametype

// IETF HTTP/2 Frame Types
const (
	DATA            uint8 = 0x00
	HEADERS         uint8 = 0x01
	PRIORITY        uint8 = 0x02
	RST_STREAM      uint8 = 0x03
	SETTINGS        uint8 = 0x04
	PUSH_PROMISE    uint8 = 0x05
	PING            uint8 = 0x06
	GOAWAY          uint8 = 0x07
	WINDOW_UPDATE   uint8 = 0x08
	CONTINUATION    uint8 = 0x09
	ALTSVC          uint8 = 0x0A
	ORIGIN          uint8 = 0x0C
	PRIORITY_UPDATE uint8 = 0x10
)

// SPDY Frame Types (not IANA assigned)
// See https://github.com/google/quiche/blob/main/quiche/http2/core/spdy_protocol.h
const (
	ACCEPT_CH uint8 = 0x89 // draft-davidben-http-client-hint-reliability-03
)
