package p1493

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestLongestSubarray_1(t *testing.T) {
	for _, s := range solutions() {
		nums := []int{1, 1, 0, 1}
		assert.Equal(t, 3, s.longestSubarray(nums))

		nums = []int{0, 1, 1, 1, 0, 1, 1, 0, 1}
		assert.Equal(t, 5, s.longestSubarray(nums))

		nums = []int{1, 1, 1}
		assert.Equal(t, 2, s.longestSubarray(nums))

		nums = []int{1, 1}
		assert.Equal(t, 1, s.longestSubarray(nums))

		nums = []int{1}
		assert.Equal(t, 0, s.longestSubarray(nums))

		nums = []int{}
		assert.Equal(t, 0, s.longestSubarray(nums))
	}
}

func solutions() []longestOnes {
	return []longestOnes{
		&Solution1{},
	}
}
