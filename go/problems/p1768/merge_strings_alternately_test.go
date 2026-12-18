package p1768

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestLen_2(t *testing.T) {
	word1 := "xyz"
	assert.Equal(t, 3, len(word1))
	byte1 := []byte(word1)
	assert.Equal(t, 3, len(byte1))
	rune1 := []rune(word1)
	assert.Equal(t, 3, len(rune1))

	word1 = "阳光明媚"
	assert.Equal(t, 3*4, len(word1))
	byte1 = []byte(word1)
	assert.Equal(t, 3*4, len(byte1))
	rune1 = []rune(word1)
	assert.Equal(t, 1*4, len(rune1))

	word1 = "阳光明媚xyz"
	assert.Equal(t, 3*4+3, len(word1))
	byte1 = []byte(word1)
	assert.Equal(t, 3*4+3, len(byte1))
	rune1 = []rune(word1)
	assert.Equal(t, 1*4+3, len(rune1))
}

func TestMergeAlternately_1(t *testing.T) {
	for _, s := range solutions() {
		word1 := "abcdefg"
		word2 := "xyz"
		expected := "axbyczdefg"
		actual := s.mergeAlternately(word1, word2)
		assert.Equal(t, expected, actual)
	}
}

func TestMergeAlternately2_1(t *testing.T) {
	s := Solution1{}
	word1 := "abcdefg"
	word2 := "xyz"
	expected := "axbyczdefg"
	actual := s.mergeAlternately2(word1, word2)
	assert.Equal(t, expected, actual)
}

func TestMergeAlternately_2(t *testing.T) {
	for _, s := range solutions() {
		word1 := "锄禾日当午abcdefg"
		word2 := "阳光明媚xyz"
		expected := "锄阳禾光日明当媚午xaybzcdefg"
		actual := s.mergeAlternately2(word1, word2)
		assert.Equal(t, expected, actual)
	}
}

func solutions() []mergeStringsAlternately {
	return []mergeStringsAlternately{
		&Solution1{},  &Solution0{},
	}
}
