package p2215

import (
	"sort"
	"testing"

	"leetcode/golang/problems/common"

	"github.com/stretchr/testify/assert"
)

func TestDifference_1(t *testing.T) {
	for _, s := range solutions() {
		nums1 := []int{1, 2, 3}
		nums2 := []int{2, 4, 6}
		expected := [][]int{{1, 3}, {4, 6}}
		actual := s.findDifference(nums1, nums2)
		sort.Ints(actual[0])
		sort.Ints(actual[1])
		assert.Equal(t, expected, actual)
		common.AssertArrayEqual(t, expected[0], actual[0])
		common.AssertArrayEqual(t, expected[1], actual[1])

		nums1 = []int{1, 2, 3, 3}
		nums2 = []int{1, 1, 2, 2}
		expected = [][]int{{3}, {}}
		actual = s.findDifference(nums1, nums2)
		sort.Ints(actual[0])
		sort.Ints(actual[1])
		assert.Equal(t, expected, actual)
		common.AssertArrayEqual(t, expected[0], actual[0])
		common.AssertArrayEqual(t, expected[1], actual[1])

		nums1 = []int{1, 3, 5, 7, 9}
		nums2 = []int{2, 4, 6, 8, 10}
		expected = [][]int{{1, 3, 5, 7, 9}, {2, 4, 6, 8, 10}}
		actual = s.findDifference(nums1, nums2)
		sort.Ints(actual[0])
		sort.Ints(actual[1])
		assert.Equal(t, expected, actual)
		common.AssertArrayEqual(t, expected[0], actual[0])
		common.AssertArrayEqual(t, expected[1], actual[1])
	}
}

func solutions() []differenceOfArrays {
	return []differenceOfArrays{
		&Solution1{},
	}
}
