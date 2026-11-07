package converter

func ReverseBits64(n uint64) uint64 {
	n = ((n & 0xFFFFFFFF00000000) >> 32) |
		((n & 0x00000000FFFFFFFF) << 32)
	n = ((n & 0xFFFF0000FFFF0000) >> 16) |
		((n & 0x0000FFFF0000FFFF) << 16)
	n = ((n & 0xFF00FF00FF00FF00) >> 8) |
		((n & 0x00FF00FF00FF00FF) << 8)
	n = ((n & 0xF0F0F0F0F0F0F0F0) >> 4) |
		((n & 0x0F0F0F0F0F0F0F0F) << 4)
	n = ((n & 0xCCCCCCCCCCCCCCCC) >> 2) |
		((n & 0x3333333333333333) << 2)
	return ((n & 0xAAAAAAAAAAAAAAAA) >> 1) |
		((n & 0x5555555555555555) << 1)
}

func ReverseBits32(n uint32) uint32 {
	n = ((n & 0xFFFF0000) >> 16) |
		((n & 0x0000FFFF) << 16)
	n = ((n & 0xFF00FF00) >> 8) |
		((n & 0x00FF00FF) << 8)
	n = ((n & 0xF0F0F0F0) >> 4) |
		((n & 0x0F0F0F0F) << 4)
	n = ((n & 0xCCCCCCCC) >> 2) |
		((n & 0x33333333) << 2)
	return ((n & 0xAAAAAAAA) >> 1) |
		((n & 0x55555555) << 1)
}
