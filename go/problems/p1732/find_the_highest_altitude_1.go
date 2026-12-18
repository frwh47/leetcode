package p1732

type Solution1 struct{}

// 时间复杂度 O(N)
// 空间复杂度 O(1)
func (s *Solution1) largestAltitude(gain []int) int {
	largest, altitue := 0, 0
	for _, g := range gain {
		altitue += g
		largest = max(largest, altitue)
	}
	return largest
}
