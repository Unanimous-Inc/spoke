package pat

import "encoding/binary"

const (
	swarOnes = 0x0101010101010101
	swarHigh = 0x8080808080808080
)

// Memchr returns the index of the first occurrence of c in b, or -1. It walks
// the buffer eight bytes at a time with the usual zero-byte trick, which on
// hardware without AVX2 is several times faster than a byte loop.
func Memchr(b []byte, c byte) int {
	i := 0
	mask := uint64(c) * swarOnes
	for ; i+8 <= len(b); i += 8 {
		x := binary.LittleEndian.Uint64(b[i:]) ^ mask
		if (x-swarOnes)&^x&swarHigh != 0 {
			for j := i; j < i+8; j++ {
				if b[j] == c {
					return j
				}
			}
		}
	}
	for ; i < len(b); i++ {
		if b[i] == c {
			return i
		}
	}
	return -1
}

// memchrNotNewline returns the index of the first byte other than '\n'.
func memchrNotNewline(b []byte) int {
	return indexFunc(b, func(c byte) bool { return c != '\n' })
}

func indexFunc(b []byte, ok func(byte) bool) int {
	for i := 0; i < len(b); i++ {
		if ok(b[i]) {
			return i
		}
	}
	return -1
}
