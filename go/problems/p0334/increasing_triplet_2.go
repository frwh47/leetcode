package p334

type Solution2 struct{}

// 我们可以计算出 第i个元素 之前最小的值 和 之后最大的值，如果这三个值依次递增就符合题目要求
// 用leftMin数组记录从最左端到当前位置的最小值
// 用rightMax数组记录从最右端到当前位置的最大值
// 判断是否有 leftMin[i] < nums[i] < rightMax[i]
// 时间复杂度 O(N)
// 空间复杂度 O(N)
func (s *Solution2) increasingTriplet(nums []int) bool {
	size := len(nums)
	leftMin := make([]int, size)
	rightMax := make([]int, size)
	if size > 0 {
		leftMin[0] = nums[0]
		rightMax[size-1] = nums[size-1]
	}
	for i := 1; i < size; i++ {
		leftMin[i] = min(leftMin[i-1], nums[i-1])
	}
	for i := size - 2; i >= 0; i-- {
		rightMax[i] = max(rightMax[i+1], nums[i+1])
	}
	for i := 1; i < size-1; i++ {
		if leftMin[i] < nums[i] && nums[i] < rightMax[i] {
			return true
		}
	}
	return false
}
