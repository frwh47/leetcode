package p0394

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestDecodeString_1(t *testing.T) {
	for _, so := range solutions() {
		s := "3[a]2[bc]"
		expected := "aaabcbc"
		actual := so.decodeString(s)
		msg := toMsg(t, so, expected, actual)
		assert.Equal(t, expected, actual, msg)

		s = "3[a2[c]]"
		expected = "accaccacc"
		actual = so.decodeString(s)
		msg = toMsg(t, so, expected, actual)
		assert.Equal(t, expected, actual, msg)

		s = "2[abc]3[cd]ef"
		expected = "abcabccdcdcdef"
		actual = so.decodeString(s)
		msg = toMsg(t, so, expected, actual)
		assert.Equal(t, expected, actual, msg)

		s = "1[12[a]13[b]ef]"
		expected = "aaaaaaaaaaaabbbbbbbbbbbbbef"
		actual = so.decodeString(s)
		msg = toMsg(t, so, expected, actual)
		assert.Equal(t, expected, actual, msg)
	}
}

func toMsg(t *testing.T, so, expected, actual any) string {
	return fmt.Sprintf("%s %T not equal\nexpected %v\n  actual %v", t.Name(), so, expected, actual)
}

func solutions() []decodeString {
	return []decodeString{
		&Solution1{}, &Solution2{}, &Solution3{},
	}
}
