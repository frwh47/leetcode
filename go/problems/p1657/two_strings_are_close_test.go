package p1657

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestCloseStrings_1(t *testing.T) {
	for _, s := range solutions() {
		word1 := "abc"
		word2 := "bca"
		assert.True(t, s.closeStrings(word1, word2))

		word1 = "cabbba"
		word2 = "abbccc"
		assert.True(t, s.closeStrings(word1, word2))
	}
}

func TestCloseStrings_2(t *testing.T) {
	for _, s := range solutions() {
		word1 := "a"
		word2 := "aa"
		assert.False(t, s.closeStrings(word1, word2))

		word1 = "abc"
		word2 = "aac"
		assert.False(t, s.closeStrings(word1, word2))

		word1 = "abccc"
		word2 = "aabbc"
		assert.False(t, s.closeStrings(word1, word2))

		word1 = "uau"
		word2 = "ssx"
		assert.False(t, s.closeStrings(word1, word2))
	}
}

func solutions() []determineIfTwoStringsAreClose {
	return []determineIfTwoStringsAreClose{
		&Solution1{}, &Solution2{},
		&Solution3{},
	}
}
