package p0724

type Solution1 struct{}

// 时间复杂度 O(N)
// 空间复杂度 O(N)
func (s *Solution1) pivotIndex(nums []int) int {
	n := len(nums)
	rightSum := make([]int, n)

	for i := n - 2; i >= 0; i-- {
		rightSum[i] = rightSum[i+1] + nums[i+1]
	}
	leftSum := 0
	for i := 0; i < n; i++ {
		if leftSum == rightSum[i] {
			return i
		}
		leftSum += nums[i]
	}
	return -1
}
