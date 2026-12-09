package pkg

import (
	"math/bits"
	"slices"

	"github.com/AuraReaper/ccb3sum/pkg/utils"
)

const (
	IV0 uint32 = 0x6a09e667
	IV1 uint32 = 0xbb67ae85
	IV2 uint32 = 0x3c6ef372
	IV3 uint32 = 0xa54ff53a
	IV4 uint32 = 0x510e527f
	IV5 uint32 = 0x9b05688c
	IV6 uint32 = 0x1f83d9ab
	IV7 uint32 = 0x5be0cd19
)

const (
	NONE                uint32 = 0
	CHUNK_START         uint32 = 1
	CHUNK_END           uint32 = 2
	PARENT              uint32 = 4
	ROOT                uint32 = 8
	KEYED_HASH          uint32 = 16
	DERIVE_KEY_CONTEXT  uint32 = 32
	DERIVE_KEY_MATERIAL uint32 = 64
)

var P = []int{2, 6, 3, 10, 7, 0, 4, 13, 1, 11, 12, 5, 9, 14, 15, 8}

// TODO:= can chaqnge bool flags to const of vals -1, 0, 1
func CompressChunk(data []byte, t uint64, isRoot, isParent bool) []byte {
	h := []uint32{IV0, IV1, IV2, IV3, IV4, IV5, IV6, IV7}
	var output []uint32

	if len(data) <= 64 {
		m, b := utils.BlockToWords(data)
		var flags uint32

		if isRoot {
			flags = ROOT | PARENT
		} else if isParent {
			flags = PARENT
		} else {
			flags = CHUNK_START | CHUNK_END
		}
		output = CompressBlock(h, m, t, b, flags)
		return utils.Digest(output)
	}

	if isRoot {
		blockIdx := 0
		for block := range slices.Chunk(data, 64) {
			m, b := utils.BlockToWords(block)
			if blockIdx == 0 {
				output = CompressBlock(h, m, t, b, PARENT|ROOT)
			} else {
				copy(h, output[:8])
				output = CompressBlock(h, m, t, b, NONE)
			}

			blockIdx++
		}
	} else if isParent {
		blockIdx := 0
		for block := range slices.Chunk(data, 64) {
			m, b := utils.BlockToWords(block)
			if blockIdx == 0 {
				output = CompressBlock(h, m, t, b, PARENT)
			} else {
				copy(h, output[:8])
				output = CompressBlock(h, m, t, b, NONE)
			}

			blockIdx++
		}
	} else {
		lastIdx := (len(data)+63)/64 - 1
		blockIdx := 0

		for block := range slices.Chunk(data, 64) {
			m, b := utils.BlockToWords(block)

			if blockIdx == 0 {
				output = CompressBlock(h, m, t, b, CHUNK_START)
			} else {
				copy(h, output[:8])
				if blockIdx == lastIdx {
					output = CompressBlock(h, m, t, b, CHUNK_END)
					break
				}

				output = CompressBlock(h, m, t, b, NONE)
			}

			blockIdx++
		}
	}

	return utils.Digest(output)
}

func CompressBlock(h, m []uint32, t uint64, b, d uint32) []uint32 {
	v := make([]uint32, 16)

	copy(v[:8], h)
	v[8], v[9], v[10], v[11] = IV0, IV1, IV2, IV3
	v[12] = uint32(t)
	v[13] = uint32(t >> 32)
	v[14] = b
	v[15] = d

	m = append([]uint32(nil), m...) // clone of original m

	for range 7 {
		G(v, 0, 4, 8, 12, m[0], m[1])
		G(v, 1, 5, 9, 13, m[2], m[3])
		G(v, 2, 6, 10, 14, m[4], m[5])
		G(v, 3, 7, 11, 15, m[6], m[7])
		G(v, 0, 5, 10, 15, m[8], m[9])
		G(v, 1, 6, 11, 12, m[10], m[11])
		G(v, 2, 7, 8, 13, m[12], m[13])
		G(v, 3, 4, 9, 14, m[14], m[15])

		var tmp [16]uint32
		for i := range 16 {
			tmp[i] = m[P[i]]
		}

		copy(m, tmp[:])
	}

	res := make([]uint32, 16)

	for i := range 8 {
		res[i] = v[i] ^ v[i+8]
		res[i+8] = v[i+8] ^ h[i]
	}

	return res
}

func CompressSingleChunk(data []byte) []byte {
	h := []uint32{IV0, IV1, IV2, IV3, IV4, IV5, IV6, IV7}
	var output []uint32

	lastIdx := (len(data)+63)/64 - 1
	blockIdx := 0

	for block := range slices.Chunk(data, 64) {
		m, b := utils.BlockToWords(block)

		if blockIdx == 0 {
			output = CompressBlock(h, m, 0, b, CHUNK_START)
		} else {
			copy(h, output[:8])
			if blockIdx == lastIdx {
				output = CompressBlock(h, m, 0, b, CHUNK_END|ROOT)
				break
			}

			output = CompressBlock(h, m, 0, b, NONE)
		}

		blockIdx++
	}

	return utils.Digest(output)
}

func CompressSingelBlock(data []byte) []uint32 {
	h := []uint32{IV0, IV1, IV2, IV3, IV4, IV5, IV6, IV7}
	m, b := utils.BlockToWords(data)
	output := CompressBlock(h, m, 0, b, CHUNK_START|CHUNK_END|ROOT)
	return output
}

func G(v []uint32, a, b, c, d int, mx, my uint32) {
	v[a] = v[a] + v[b] + mx
	v[d] = bits.RotateLeft32(v[d]^v[a], -16)
	v[c] = v[c] + v[d]
	v[b] = bits.RotateLeft32(v[b]^v[c], -12)
	v[a] = v[a] + v[b] + my
	v[d] = bits.RotateLeft32(v[d]^v[a], -8)
	v[c] = v[c] + v[d]
	v[b] = bits.RotateLeft32(v[b]^v[c], -7)
}
