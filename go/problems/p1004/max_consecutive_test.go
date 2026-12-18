package p1004

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestLongestOnes(t *testing.T) {
	for _, s := range solutions() {
		nums := []int{1, 1, 1, 0, 0, 0, 1, 1, 1, 1, 0}
		k := 2
		assert.Equal(t, 6, s.longestOnes(nums, k))

		nums = []int{1, 1, 1, 0, 0, 0, 1, 1, 1, 1, 0}
		k = 1
		assert.Equal(t, 5, s.longestOnes(nums, k))

		nums = []int{1, 1, 1, 0, 0, 0, 1, 1, 1, 1, 0}
		k = 3
		assert.Equal(t, 10, s.longestOnes(nums, k))

		nums = []int{0, 0, 1, 1, 0, 0, 1, 1, 1, 0, 1, 1, 0, 0, 0, 1, 1, 1, 1}
		k = 3
		assert.Equal(t, 10, s.longestOnes(nums, k))

		nums = []int{0, 0, 1, 1, 0, 0, 1, 1, 1, 0, 1, 1, 0, 0, 0, 1, 1, 1, 1}
		k = 1
		assert.Equal(t, 6, s.longestOnes(nums, k))

		nums = []int{0, 0, 1, 1, 0, 0, 1, 1, 1, 0, 1, 1, 0, 0, 0, 1, 1, 1, 1}
		k = 0
		assert.Equal(t, 4, s.longestOnes(nums, k))
	}
}

func solutions() []maxConsecutiveOnes {
	return []maxConsecutiveOnes{
		&Solution0{}, &Solution1{}, &Solution2{},
	}
}
