package h2

import (
	"fmt"
	"strings"

	"gitlab.com/CoiaPrant/lib/net/transport/tls/application_settings/h2/constants/frametype"
	"gitlab.com/CoiaPrant/lib/unsafe"
	"golang.org/x/crypto/cryptobyte"
)

type ClientHint struct {
	Origin string
	Value  string
}

var _ Frame = (*FrameAcceptCH)(nil)

type FrameAcceptCH struct {
	Entries []ClientHint
}

func (f *FrameAcceptCH) Type() uint8 {
	return frametype.ACCEPT_CH
}

func (f *FrameAcceptCH) Flags() uint8 {
	return 0
}

func (f *FrameAcceptCH) StreamID() uint32 {
	return 0
}

func (f *FrameAcceptCH) Length() uint32 {
	var n uint32
	for i := range f.Entries {
		n += 2
		n += uint32(len(f.Entries[i].Origin))
		n += 2
		n += uint32(len(f.Entries[i].Value))
	}
	return n
}

func (f *FrameAcceptCH) Marshal(b *cryptobyte.Builder) error {
	// draft-davidben-http-client-hint-reliability-03, Section 4.1
	for i := range f.Entries {
		b.AddUint16LengthPrefixed(func(b *cryptobyte.Builder) {
			b.AddBytes(unsafe.StringData(f.Entries[i].Origin))
		})
		b.AddUint16LengthPrefixed(func(b *cryptobyte.Builder) {
			b.AddBytes(unsafe.StringData(f.Entries[i].Value))
		})
	}
	return nil
}

func (f *FrameAcceptCH) Parse(flags uint8, streamID uint32, s cryptobyte.String) error {
	if streamID != 0 {
		return errForbiddenStreamID
	}

	if flags != 0 {
		return errForbiddenFlag
	}

	for !s.Empty() {
		var origin, value cryptobyte.String
		if !s.ReadUint16LengthPrefixed(&origin) || !s.ReadUint16LengthPrefixed(&value) {
			return errDecode
		}

		f.Entries = append(f.Entries, ClientHint{
			Origin: unsafe.DataString(origin),
			Value:  unsafe.DataString(value),
		})
	}
	return nil
}

func (f *FrameAcceptCH) GoString() string {
	var b strings.Builder

	b.WriteString("Frame: ACCEPT_CH (0x89)\n")
	if len(f.Entries) == 0 {
		b.WriteString("└── <EMPTY>")
		return b.String()
	}

	lastEntry := len(f.Entries) - 1
	for i := range f.Entries {
		if i != lastEntry {
			fmt.Fprintf(&b, "├── Origin: %q\n", f.Entries[i].Origin)
			fmt.Fprintf(&b, "│   Value : %q\n", f.Entries[i].Value)
			continue
		}

		fmt.Fprintf(&b, "└── Origin: %q\n", f.Entries[i].Origin)
		fmt.Fprintf(&b, "    Value : %q\n", f.Entries[i].Value)
	}
	return b.String()
}
