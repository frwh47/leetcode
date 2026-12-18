package p0011

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestMaxArea(t *testing.T) {
	for _, s := range solutions() {
		height := []int{1, 8, 6, 2, 5, 4, 8, 3, 7}
		expected := 49
		actual := s.maxArea(height)
		assert.Equal(t, expected, actual)

		height = []int{1, 1}
		expected = 1
		actual = s.maxArea(height)
		assert.Equal(t, expected, actual)
	}
}

func solutions() []containerWithMostWater {
	return []containerWithMostWater{
		&Solution2{}, &Solution3{},
	}
}
