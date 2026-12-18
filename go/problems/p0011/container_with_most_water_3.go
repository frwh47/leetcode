package p0011

type Solution3 struct{}

// 时间复杂度 O(N*N)
// 空间复杂度 O(1)
func (s *Solution3) maxArea(height []int) int {
	maximum := 0
	length := len(height)

	for i := 0; i < length; i++ {
		for j := i + 1; j < length; j++ {
			area := (j - i) * min(height[i], height[j])
			maximum = max(area, maximum)
		}
	}
	return maximum
}
