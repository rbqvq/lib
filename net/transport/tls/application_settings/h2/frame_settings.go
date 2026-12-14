package h2

import (
	"fmt"
	"strings"

	"gitlab.com/CoiaPrant/lib/net/transport/tls/application_settings/h2/constants/frametype"
	"gitlab.com/CoiaPrant/lib/net/transport/tls/application_settings/h2/constants/settings"
	"golang.org/x/crypto/cryptobyte"
)

type Setting struct {
	ID    settings.ID
	Value uint32
}

var _ Frame = (*FrameSettings)(nil)

type FrameSettings struct {
	Entries []Setting
}

func (f *FrameSettings) Type() uint8 {
	return frametype.SETTINGS
}

func (f *FrameSettings) Flags() uint8 {
	return 0
}

func (f *FrameSettings) StreamID() uint32 {
	return 0
}

func (f *FrameSettings) Length() uint32 {
	return uint32(len(f.Entries) * 6)
}

func (f *FrameSettings) Marshal(b *cryptobyte.Builder) error {
	for i := range f.Entries {
		b.AddUint16(uint16(f.Entries[i].ID))
		b.AddUint32(f.Entries[i].Value)
	}
	return nil
}

func (f *FrameSettings) Parse(flags uint8, streamID uint32, s cryptobyte.String) error {
	if streamID != 0 {
		return errForbiddenStreamID
	}

	if flags&settings.ACK_FLAG != 0 {
		return errForbiddenFlag
	}

	for !s.Empty() {
		var id settings.ID
		var value uint32
		if !s.ReadUint16((*uint16)(&id)) || !s.ReadUint32(&value) {
			return errDecode
		}
		f.Entries = append(f.Entries, Setting{ID: id, Value: value})
	}
	return nil
}

func (f *FrameSettings) GoString() string {
	var b strings.Builder
	b.WriteString("Frame: SETTINGS (0x04)\n")
	if len(f.Entries) == 0 {
		b.WriteString("└── <EMPTY>")
		return b.String()
	}

	lastEntry := len(f.Entries) - 1
	for i := range f.Entries {
		if i != lastEntry {
			fmt.Fprintf(&b, "├── %-30s %d\n", f.Entries[i].ID, f.Entries[i].Value)
			continue
		}

		fmt.Fprintf(&b, "└── %-30s %d", f.Entries[i].ID, f.Entries[i].Value)
	}
	return b.String()
}
