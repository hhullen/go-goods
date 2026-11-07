package converter

import (
	"strings"
	"testing"
)

func TestReverseBits64(t *testing.T) {
	t.Parallel()

	tests := []struct {
		norm     uint64
		reversed uint64
	}{
		{0, 0},
		{0xFF00000000000000, 0x00000000000000FF},
		{0xFF00FF00000000FF, 0xFF00000000FF00FF},
		{0x000000FF000000FF, 0xFF000000FF000000},
	}

	for _, tt := range tests {
		res := ReverseBits64(tt.norm)
		if res != tt.reversed {
			t.Errorf("ReverseBits64(%s)\ndoes %s\nwant %s", bits2Str((tt.norm)), bits2Str((res)), bits2Str(tt.reversed))
		}
	}
}

func TestReverseBits32(t *testing.T) {
	t.Parallel()

	tests := []struct {
		norm     uint32
		reversed uint32
	}{
		{0, 0},
		{0xFF000000, 0x000000FF},
		{0xFF0F0000, 0x0000F0FF},
		{0x000F0F00, 0x00F0F000},
	}

	for _, tt := range tests {
		res := ReverseBits32(tt.norm)
		if res != tt.reversed {
			t.Errorf("ReverseBits32(%s)\ndoes %s\nwant %s", bits2Str(uint64(tt.norm)), bits2Str(uint64(res)), bits2Str(uint64(tt.reversed)))
		}
	}
}

func bits2Str(n uint64) string {
	var sb strings.Builder
	sb.Grow(64)
	for i := 0; i < 64; i++ {
		if n&(1<<uint(63-i)) != 0 {
			sb.WriteByte('1')
		} else {
			sb.WriteByte('0')
		}
	}
	return sb.String()
}
