package p0373

import (
	"leetcode/golang/problems/common"
	"testing"
)

func TestKSmallestPairs_1(t *testing.T) {
	nums1 := []int{1, 7, 11, 18, 20}
	nums2 := []int{2, 4, 6}
	k := 3
	expected := [][]int{{1, 2}, {1, 4}, {1, 6}}
	test(t, nums1, nums2, k, expected)
}

func TestKSmallestPairs_2(t *testing.T) {
	nums1 := []int{1, 1, 2}
	nums2 := []int{1, 1, 3, 3, 3, 3, 3, 3}
	k := 2
	expected := [][]int{{1, 1}, {1, 1}}
	test(t, nums1, nums2, k, expected)
}

func TestKSmallestPairs_3(t *testing.T) {
	nums1 := []int{1, 2}
	nums2 := []int{3}
	k := 3
	expected := [][]int{{1, 3}, {2, 3}}
	test(t, nums1, nums2, k, expected)
}

func test(t *testing.T, nums1, nums2 []int, k int, expected [][]int) {
	for _, s := range solutions() {
		actual := s.kSmallestPairs(nums1, nums2, k)

		//fmt.Println("expected: ", expected)
		//fmt.Println("  actual: ", actual)
		common.Assert2DArrayEqual(t, expected, actual)
	}
}

func solutions() []kSmallestPairs {
	return []kSmallestPairs{
		&Solution1{},
		&Solution2{},
	}
}
