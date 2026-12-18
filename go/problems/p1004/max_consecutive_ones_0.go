package p1004

type Solution0 struct{}

// 把题目转化为 求包含不超过k个0的最长子串，用滑动窗口记录子串长度，维持不超过k个0
// 时间复杂度 O(N)
// 空间复杂度 O(1)
func (so *Solution0) longestOnes(nums []int, k int) int {
	longest := 0
	left, count0 := 0, 0
	for right, n := range nums {
		if n == 0 {
			// 右边有0进入窗口
			count0++
		}
		if count0 > k {
			// 从左边排除一个0，保持窗口内不超过k个0
			for nums[left] == 1 {
				left++
			}
			count0--
			left++
		}
		longest = max(longest, right-left+1)
	}

	return longest
}
