package p0011

type Solution2 struct{}

// 时间复杂度 O(N)
// 空间复杂度 O(1)
func (s *Solution2) maxArea(height []int) int {
	maximum := 0

	for left, right := 0, len(height)-1; left < right; {
		area := (right - left) * min(height[left], height[right])
		maximum = max(maximum, area)

		if height[left] > height[right] {
			right--
		} else {
			left++
		}
	}
	return maximum
}
