package utils

import "encoding/binary"

func BytesToUint32s(b []byte) []uint32 {
	words := make([]uint32, len(b)/4)
	for i := range words {
		words[i] = binary.LittleEndian.Uint32(b[i*4 : (i+1)*4])
	}
	return words
}

func BlockToWords(block []byte) (m []uint32, b uint32) {
	var buf [64]byte
	copy(buf[:], block)
	b = uint32(len(block))
	m = make([]uint32, 16)

	for i := range 16 {
		m[i] = binary.LittleEndian.Uint32(buf[4*i : 4*i+4])
	}

	return
}

func Digest(out []uint32) []byte {
	res := make([]byte, 32)

	for i := range 8 {
		binary.LittleEndian.PutUint32(res[4*i:], out[i])
	}

	return res
}
