package p0238

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestProductExceptSelf(t *testing.T) {
	for _, s := range solutions() {
		nums := []int{1, 2, 3, 4, 5, 6}
		expected := []int{720, 360, 240, 180, 144, 120}
		actual := s.productExceptSelf(nums)
		assert.Equal(t, expected, actual)

		nums = []int{0, 1, 2, 3, 4, 5}
		expected = []int{120, 0, 0, 0, 0, 0}
		actual = s.productExceptSelf(nums)
		assert.Equal(t, expected, actual)

		nums = []int{0, 1, 2, 3, 4, 0}
		expected = []int{0, 0, 0, 0, 0, 0}
		actual = s.productExceptSelf(nums)
		assert.Equal(t, expected, actual)

		nums = []int{}
		expected = []int{}
		actual = s.productExceptSelf(nums)
		assert.Equal(t, expected, actual)

		nums = nil
		expected = []int{}
		actual = s.productExceptSelf(nums)
		assert.Equal(t, expected, actual)
	}
}

func solutions() []productOfArrayExceptSelf {
	return []productOfArrayExceptSelf{
		&Solution1{},
		&Solution2{},
		&Solution3{},
	}
}
