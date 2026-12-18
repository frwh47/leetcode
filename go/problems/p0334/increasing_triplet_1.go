package p334

import "math"

type Solution1 struct{}

// 时间复杂度 O(N)
// 空间复杂度 O(1)
func (s *Solution1) increasingTriplet(nums []int) bool {
	// first 当前最小值
	// second 之前至少有一个比 second 更小
	first, second := math.MaxInt, math.MaxInt
	for _, n := range nums {
		if n > second {
			return true
		}
		if n > first {
			second = n
		} else {
			first = n
		}
	}
	return false
}
