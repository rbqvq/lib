package rand

import (
	"gitlab.com/CoiaPrant/lib/unsafe"
	"gitlab.com/go-extension/rand"
)

func Int(min, max int) int {
	if min == max {
		return min
	}

	if min > max {
		min, max = max, min
	}

	n := uint64(uint(max)-uint(min)) + 1
	if n == 0 {
		return int(rand.Standard.Uint64())
	}

	return min + int(rand.Standard.Uint64N(n))
}

func Uint16(min, max uint16) uint16 {
	if min == max {
		return min
	}

	if min > max {
		min, max = max, min
	}

	return min + uint16(rand.Standard.Uint32N(uint32(max-min)+1))
}

func String(n int) string {
	const chars = "0123456789abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ"

	str := make([]byte, n)
	for i := 0; i < n; {
		// Each value has ten 6-bit indexes, the ones out of range are skipped.
		v := rand.Standard.Uint64()
		for j := 0; j < 10 && i < n; j++ {
			if k := v & 63; k < uint64(len(chars)) {
				str[i] = chars[k]
				i++
			}
			v >>= 6
		}
	}

	return unsafe.DataString(str)
}
