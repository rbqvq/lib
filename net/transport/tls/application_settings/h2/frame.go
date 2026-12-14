package h2

import (
	"errors"

	"gitlab.com/CoiaPrant/lib/net/transport/tls/application_settings/h2/constants/frametype"
	"golang.org/x/crypto/cryptobyte"
)

var (
	errFrameTooLarge    = errors.New("net/transport/tls/application_settings/h2: frame too large")
	errStreamIDTooLarge = errors.New("net/transport/tls/application_settings/h2: stream ID too large")

	errDecode            = errors.New("net/transport/tls/application_settings/h2: failed to decode")
	errForbiddenFrame    = errors.New("net/transport/tls/application_settings/h2: server sent a forbidden frame")
	errForbiddenStreamID = errors.New("net/transport/tls/application_settings/h2: server sent a forbidden stream ID")
	errForbiddenFlag     = errors.New("net/transport/tls/application_settings/h2: server sent a forbidden flag")
)

type Frame interface {
	Type() uint8
	Flags() uint8
	StreamID() uint32
	Length() uint32
	cryptobyte.MarshalingValue
	Parse(flags uint8, streamID uint32, s cryptobyte.String) error
}

// Build builds a Chromium HTTP/2 application settings (ALPS) payload from a list of frames.
//
// Although draft-vvv-httpbis-alps allows a SETTINGS frame carried in ALPS to
// replace the initial HTTP/2 SETTINGS frame on the connection, Chromium still
// expects the first HTTP/2 frame to be a SETTINGS frame.
//
// Chromium has a bug decoding large (>128 bytes) ACCEPT_CH frames.
// If Legacy ALPS (17513) is used, large ACCEPT_CH frames MAY not be
// decoded correctly.
//
// See https://crbug.com/1292069.
func Build(frames ...Frame) ([]byte, error) {
	var b cryptobyte.Builder
	for _, f := range frames {
		if f.Length() > 0xFFFFFF {
			return nil, errFrameTooLarge
		}
		if f.StreamID() > 0x7FFFFFFF {
			return nil, errStreamIDTooLarge
		}

		b.AddUint24(uint32(f.Length()))
		b.AddUint8(f.Type())
		b.AddUint8(f.Flags())
		b.AddUint32(f.StreamID())
		b.AddValue(f)
	}
	return b.Bytes()
}

// Parse parses a Chromium HTTP/2 application settings (ALPS) payload into a
// list of frames.
//
// Frames forbidden by Chromium HTTP/2 ALPS cause an error. Unknown extension
// frames are ignored, matching Chromium's implementation.
//
// See https://github.com/chromium/chromium/blob/main/net/spdy/alps_decoder.cc
func Parse(data []byte) ([]Frame, error) {
	var frames []Frame

	s := cryptobyte.String(data)
	for !s.Empty() {
		var length, streamID uint32
		var frameType, flags uint8
		if !s.ReadUint24(&length) ||
			!s.ReadUint8(&frameType) ||
			!s.ReadUint8(&flags) ||
			!s.ReadUint32(&streamID) {
			return nil, errDecode
		}
		// reserved := streamID & 0x80000000
		streamID &= 0x7FFFFFFF

		var payload []byte
		if !s.ReadBytes(&payload, int(length)) {
			return nil, errDecode
		}
		s := cryptobyte.String(payload)

		switch frameType {
		case frametype.DATA,
			frametype.HEADERS,
			frametype.PRIORITY,
			frametype.RST_STREAM,
			frametype.PUSH_PROMISE,
			frametype.PING,
			frametype.GOAWAY,
			frametype.WINDOW_UPDATE,
			frametype.CONTINUATION:
			return nil, errForbiddenFrame
		case frametype.SETTINGS:
			f := new(FrameSettings)
			if err := f.Parse(flags, streamID, s); err != nil {
				return nil, err
			}
			frames = append(frames, f)
		case frametype.ACCEPT_CH:
			f := new(FrameAcceptCH)
			if err := f.Parse(flags, streamID, s); err != nil {
				return nil, err
			}
			frames = append(frames, f)
		default:
			// Ignore unknown frame
		}
	}
	return frames, nil
}
