package p0345

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestReverseVowels_1(t *testing.T) {
	for _, s := range solutions() {
		str := "IceCreAm"
		expected := "AceCreIm"
		actual := s.reverseVowels(str)
		assert.Equal(t, expected, actual)

		str = "hello world"
		expected = "hollo werld"
		actual = s.reverseVowels(str)
		assert.Equal(t, expected, actual)

		str = ""
		expected = ""
		actual = s.reverseVowels(str)
		assert.Equal(t, expected, actual)

		str = "hello world HELLO WORLD"
		expected = "hOllO wErld HoLLo WeRLD"
		actual = s.reverseVowels(str)
		assert.Equal(t, expected, actual)

		str = "hello "
		expected = "holle "
		actual = s.reverseVowels(str)
		assert.Equal(t, expected, actual)

		str = "xyz "
		expected = "xyz "
		actual = s.reverseVowels(str)
		assert.Equal(t, expected, actual)
	}
}

func solutions() []reverseVowelsOfAString {
	return []reverseVowelsOfAString{
		&Solution1{},
	}
}
