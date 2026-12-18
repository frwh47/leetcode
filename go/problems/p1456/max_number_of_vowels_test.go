package p1456

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestMaxVowels(t *testing.T) {
	for _, so := range solutions() {
		s := "abciiidef"
		k := 3
		assert.Equal(t, 3, so.maxVowels(s, k))

		s = "aeiou"
		k = 2
		assert.Equal(t, 2, so.maxVowels(s, k))

		s = "leetcode"
		k = 3
		assert.Equal(t, 2, so.maxVowels(s, k))

		s = "rhythms"
		k = 4
		assert.Equal(t, 0, so.maxVowels(s, k))
	}
}

func solutions() []maxNumberOfVowels {
	return []maxNumberOfVowels{
		&Solution1{}, &Solution2{}, &Solution3{},
	}
}
