package p0151

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestReverseWords(t *testing.T) {
	for _, s := range solutions() {
		str := "the sky is blue"
		expected := "blue is sky the"
		actual := s.reverseWords(str)
		assert.Equal(t, expected, actual)

		str = "  hello world  "
		expected = "world hello"
		actual = s.reverseWords(str)
		assert.Equal(t, expected, actual)

		str = "a good   example"
		expected = "example good a"
		actual = s.reverseWords(str)
		assert.Equal(t, expected, actual)

		str = "  a    good   example    "
		expected = "example good a"
		actual = s.reverseWords(str)
		assert.Equal(t, expected, actual)
	}
}

func TestReverseWords_2(t *testing.T) {
	for _, s := range solutions() {
		str := "  the   sky   is    blue    12345   "
		expected := "12345 blue is sky the"
		actual := s.reverseWords(str)
		assert.Equal(t, expected, actual)

		str = "   "
		expected = ""
		actual = s.reverseWords(str)
		assert.Equal(t, expected, actual)

		str = ""
		expected = ""
		actual = s.reverseWords(str)
		assert.Equal(t, expected, actual)
	}
}

func solutions() []reverseWords {
	return []reverseWords{
		&Solution0{}, &Solution1{}, &Solution2{}, &Solution3{},
		&Solution11{}, &Solution12{}, &Solution13{},
	}
}

func TestTrim_1(t *testing.T) {
	str := "  hello   world   "
	expected := "hello world"
	actual := string(trim(str))
	assert.Equal(t, expected, actual)
}

func TestReverse_1(t *testing.T) {
	str := "abcde"
	slice := []byte(str)
	expected := "edcba"
	reverse(slice, 0, len(str)-1)
	assert.Equal(t, expected, string(slice))
}
