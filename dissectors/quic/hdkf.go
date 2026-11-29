package quic

import (
	"crypto"
	"crypto/hkdf"
	"encoding/binary"
	"hash"

	"gitlab.com/CoiaPrant/lib/unsafe"
)

func hkdfExtract(hash func() hash.Hash, secret, salt []byte) []byte {
	out, err := hkdf.Extract(hash, secret, salt)
	if err != nil {
		panic(err.Error())
	}
	return out
}

// hkdfExpandLabel HKDF expands a label.
// Since this implementation avoids using a cryptobyte.Builder, it is about 15% faster than the
// hkdfExpandLabel in the standard pkg.
func hkdfExpandLabel(hash crypto.Hash, secret, context []byte, label string, length int) []byte {
	if len("tls13 ")+len(label) > 255 || len(context) > 255 {
		// It should be impossible for this to panic: labels are fixed strings,
		// and context is either a fixed-length computed hash, or parsed from a
		// field which has the same length limitation.
		//
		// Another reasonable approach might be to return a randomized slice if
		// we encounter an error, which would break the connection, but avoid
		// panicking. This would perhaps be safer but significantly more
		// confusing to users.
		panic("lib/dissectors/quic: hkdf label or context too long")
	}
	hkdfLabel := make([]byte, 0, 2+1+len("tls13 ")+len(label)+1+len(context))
	hkdfLabel = binary.BigEndian.AppendUint16(hkdfLabel, uint16(length))
	hkdfLabel = append(hkdfLabel, byte(len("tls13 ")+len(label)))
	hkdfLabel = append(hkdfLabel, "tls13 "...)
	hkdfLabel = append(hkdfLabel, label...)
	hkdfLabel = append(hkdfLabel, byte(len(context)))
	hkdfLabel = append(hkdfLabel, context...)

	out, err := hkdf.Expand(hash.New, secret, unsafe.DataString(hkdfLabel), length)
	if err != nil {
		panic(err.Error())
	}
	return out
}
