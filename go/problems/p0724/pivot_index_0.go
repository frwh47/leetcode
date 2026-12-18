package p0724

type Solution0 struct{}

// 时间复杂度 O(N)
// 空间复杂度 O(1)
func (s *Solution0) pivotIndex(nums []int) int {
	sum := 0
	for _, n := range nums {
		sum += n
	}

	leftSum := 0
	for i, n := range nums {
		if leftSum*2+n == sum {
			return i
		}
		leftSum += n
	}
	return -1
}
