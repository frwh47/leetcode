package p2390

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestRemoveStars_1(t *testing.T) {
	for _, so := range solutions() {
		s := "leet**cod*e"
		actual := so.removeStars(s)
		assert.Equal(t, "lecoe", actual)

		s = "erase*****"
		actual = so.removeStars(s)
		assert.Equal(t, "", actual)

		s = "abc****e"
		actual = so.removeStars(s)
		assert.Equal(t, "e", actual)

		s = "abcd"
		actual = so.removeStars(s)
		assert.Equal(t, "abcd", actual)

		s = "****"
		actual = so.removeStars(s)
		assert.Equal(t, "", actual)

		s = ""
		actual = so.removeStars(s)
		assert.Equal(t, "", actual)
	}
}

func TestSlice_1(t *testing.T) {
	d := make([]int, 5)
	d[1] = 10
	assert.Equal(t, 5, len(d))
	assert.Equal(t, 5, cap(d))
	assert.Equal(t, 0, d[0])
	assert.Equal(t, 10, d[1])
	assert.Equal(t, 0, d[2])
}

func TestSlice_2(t *testing.T) {
	d := make([]int, 0, 5)
	assert.Equal(t, 0, len(d))
	assert.Equal(t, 5, cap(d))

	d = append(d, 10)
	assert.Equal(t, 1, len(d))
	assert.Equal(t, 10, d[0])
}

func solutions() []removeStars {
	return []removeStars{
		&Solution1{}, &Solution2{},
	}
}
