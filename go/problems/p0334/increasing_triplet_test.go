package p334

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestIncreasingTriplet_1(t *testing.T) {
	for _, s := range solutions() {
		nums := []int{1, 2, 3, 4, 5}
		assert.True(t, s.increasingTriplet(nums))

		nums = []int{2, 1, 5, 0, 4, 6}
		assert.True(t, s.increasingTriplet(nums))

		nums = []int{20, 100, 10, 12, 5, 13}
		assert.True(t, s.increasingTriplet(nums))
	}
}

func TestIncreasingTriplet_2(t *testing.T) {
	for _, s := range solutions() {
		nums := []int{5, 4, 3, 2, 1}
		assert.False(t, s.increasingTriplet(nums))

		nums = []int{1, 2, 1, 2, 1, 2, 1, 2}
		assert.False(t, s.increasingTriplet(nums))
	}
}

func solutions() []increasingTripletSubsequence {
	return []increasingTripletSubsequence{
		&Solution1{}, &Solution2{},
	}
}
