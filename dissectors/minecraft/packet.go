package minecraft

import (
	"errors"
	"io"

	"gitlab.com/go-extension/bytes"
)

// maxPacketLen is the maximum length of a packet, which is the largest value of
// a 3-byte VarInt.
const maxPacketLen = 1<<21 - 1

type Packet struct {
	Data []byte
}

func Parse(r io.Reader) (*Packet, error) {
	length, err := readVarInt(r)
	if err != nil {
		return nil, err
	}

	if length > maxPacketLen {
		return nil, errors.New("lib/dissectors/minecraft: packet is too big")
	}

	data, err := readFull(r, int(length))
	if err != nil {
		return nil, err
	}

	return &Packet{
		Data: data,
	}, nil
}

func (pkt *Packet) WriteTo(w io.Writer) (int64, error) {
	size := len(pkt.Data)

	length := formatVarInt(uint32(size))
	size += len(length)

	b := bytes.NewBuffer(make([]byte, 0, size))
	b.Write(length)
	b.Write(pkt.Data)
	return b.WriteTo(w)
}
