package p0238

type Solution2 struct{}

// 根据题意，answer[i]等于nums中i左边的所有数相乘 再乘以i右边的所有数
// 先逐步计算左乘，再计算右乘，最后左乘乘右乘
// 时间复杂度 O(N)   循环三遍，左乘，右乘，结果
// 空间复杂度 O(N)   使用了三个数组保存左乘、右乘、最终结果
func (s *Solution2) productExceptSelf(nums []int) []int {
	length := len(nums)
	answer := make([]int, length)
	if length == 0 {
		return answer
	}

	// 左乘的左边界置为1
	leftProduct := make([]int, length)
	leftProduct[0] = 1
	for i := 1; i < length; i++ {
		leftProduct[i] = leftProduct[i-1] * nums[i-1]
	}

	// 右乘的右边界置为1
	rightProduct := make([]int, length)
	rightProduct[length-1] = 1
	for i := length - 2; i >= 0; i-- {
		rightProduct[i] = rightProduct[i+1] * nums[i+1]
	}

	for i := 0; i < length; i++ {
		answer[i] = leftProduct[i] * rightProduct[i]
	}
	return answer
}
