package p0238

type Solution1 struct{}

// 先逐步计算左乘，再计算右乘，最后左乘乘右乘
// 时间复杂度 O(N)   循环两遍，一遍左乘，一遍右乘和结果
// 空间复杂度 O(N)   使用一个数组保存最终结果
func (s *Solution1) productExceptSelf(nums []int) []int {
	length := len(nums)
	answer := make([]int, length)
	if length == 0 {
		return answer
	}

	answer[0] = 1
	for i := 1; i < length; i++ {
		answer[i] = answer[i-1] * nums[i-1]
	}

	rightProduct := 1
	for i := length - 2; i >= 0; i-- {
		rightProduct *= nums[i+1]
		answer[i] = answer[i] * rightProduct
	}
	return answer
}
