package p0443

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestCompress(t *testing.T) {
	for _, s := range solutions() {
		chars := []byte("abbccc")
		pos := s.compress(chars)
		assert.Equal(t, "ab2c3", string(chars[:pos]))

		chars = []byte("abcdef")
		pos = s.compress(chars)
		assert.Equal(t, "abcdef", string(chars[:pos]))

		chars = make([]byte, 0)
		for i := 0; i < 13; i++ {
			chars = append(chars, 'a')
		}
		for i := 0; i < 21; i++ {
			chars = append(chars, 'b')
		}
		for i := 0; i < 32; i++ {
			chars = append(chars, 'c')
		}
		pos = s.compress(chars)
		assert.Equal(t, "a13b21c32", string(chars[:pos]))
	}
}

func solutions() []stringCompression {
	return []stringCompression{
		&Solution2{}, &Solution1{},
	}
}
