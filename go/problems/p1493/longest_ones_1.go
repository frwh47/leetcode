package p1493

type Solution1 struct{}

// 把删除一个元素后找最长的连续1子串，等价于 寻找至多包含一个0的连续子串
// 用滑动窗口记录子串长度，维持不超过1个0
// 时间复杂度 O(N)
// 空间复杂度 O(1)
func (s *Solution1) longestSubarray(nums []int) int {
	longest, left, count0 := 0, 0, 0
	for right, n := range nums {
		if n == 0 {
			// 右边有0进入窗口
			count0++
		}
		if count0 > 1 {
			// 窗口中0大于1个，需要去掉左边的1个0
			for nums[left] == 1 {
				left++
			}
			left++
			count0--
		}
		// 题目要求删一个元素，所以长度=right-left+1 就不加1了
		longest = max(longest, right-left)
	}

	return longest
}
