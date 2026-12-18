package p0239

import (
	"leetcode/golang/problems/common"
	"testing"
)

func TestMaxSlidingWindow_1(t *testing.T) {
	nums := []int{1, 3, -1, -3, 5, 3, 6, 7}
	k := 3
	expected := []int{3, 3, 5, 5, 6, 7}

	test(t, nums, k, expected)
}

func TestMaxSlidingWindow_2(t *testing.T) {
	nums := []int{1}
	k := 1
	expected := nums

	test(t, nums, k, expected)
}

func TestMaxSlidingWindow_21(t *testing.T) {
	nums := []int{1, 2, 3, 4, 5}
	k := 1
	expected := nums

	test(t, nums, k, expected)
}

func TestMaxSlidingWindow_3(t *testing.T) {
	nums := []int{1}
	k := 2
	expected := []int{}

	test(t, nums, k, expected)
}

func TestMaxSlidingWindow_4(t *testing.T) {
	nums := []int{9, 10, 9, -7, -4, -8, 2, 9, 6, 4, 5, 3, 2}
	k := 5
	expected := []int{10, 10, 9, 9, 9, 9, 9, 9, 6}

	test(t, nums, k, expected)
}

func test(t *testing.T, nums []int, k int, expected []int) {
	for _, s := range solutions() {
		actual := s.maxSlidingWindow(nums, k)

		common.AssertArrayEqual(t, expected, actual)
	}
}
func solutions() []maxSlidingWindow {
	return []maxSlidingWindow{&Solution1{}, &Solution2{}, &Solution3{}}
}
