package p0643

type Solution1 struct{}

// var ErrInvalidK = errors.New("invalid k, k must be in [1, len(nums)]")
// 用滑动窗口 计算最大平均值
// 时间复杂度 O(N)
// 空间复杂度 O(1)
func (s *Solution1) findMaxAverage(nums []int, k int) float64 {
	if k < 1 || k > len(nums) {
		// return 0, ErrInvalidK
		return 0
	}

	sum := 0
	for i := 0; i < k; i++ {
		sum += nums[i]
	}

	maxSum := sum
	length := len(nums)
	for i := k; i < length; i++ {
		sum += nums[i] - nums[i-k]
		maxSum = max(maxSum, sum)
	}
	return float64(maxSum) / float64(k)
}
