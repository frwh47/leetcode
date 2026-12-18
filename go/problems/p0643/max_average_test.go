package p0643

import (
	"testing"

	"leetcode/golang/problems/common"

	"github.com/stretchr/testify/assert"
)

func TestMaxAverage_1(t *testing.T) {
	for _, s := range solutions() {
		nums := []int{1, 12, -5, -6, 50, 3}
		k := 4
		expected := 12.75
		common.AssertEquals(t, s, expected, s.findMaxAverage(nums, k))
		assert.Equal(t, expected, s.findMaxAverage(nums, k))

		nums = []int{5}
		k = 1
		expected = 5
		common.AssertEquals(t, s, expected, s.findMaxAverage(nums, k))
		assert.Equal(t, expected, s.findMaxAverage(nums, k))

		nums = []int{-4, -3, -2, -1}
		k = 2
		expected = -1.5
		common.AssertEquals(t, s, expected, s.findMaxAverage(nums, k))
		assert.Equal(t, expected, s.findMaxAverage(nums, k))
	}
}

func solutions() []maxAverage {
	return []maxAverage{
		&Solution1{},
	}
}
