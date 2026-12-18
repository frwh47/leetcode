package p1679

import (
	"sort"
)

type Solution2 struct{}

// 先排序，用双下标寻找两数和
// 时间复杂度 O(N*logN)  go v1.19+用的是pdqsort，快排的改进 O(N*logN)
// 空间复杂度 O(logN)  pdqsort 时间复杂度 O(logN)
func (s *Solution2) maxOperations(nums []int, k int) int {
	sort.Ints(nums)
	count := 0
	for left, right := 0, len(nums)-1; left < right; {
		sum := nums[left] + nums[right]
		if sum < k {
			left++
		} else if sum == k {
			left++
			right--
			count++
		} else {
			right--
		}
	}
	return count
}
