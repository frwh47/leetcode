package p0605

type Solution3 struct{}

// 首尾各加一个空地0作为哨兵，其余之处都按中间情况处理，简化判断
// 时间复杂度 O(N)
// 空间复杂度 O(N)
func (s *Solution3) canPlaceFlowers(flowerbed []int, n int) bool {
	size := len(flowerbed)
	bed := make([]int, size+2)
	copy(bed[1:size+1], flowerbed)

	for i := 1; i <= size && n > 0; i++ {
		if bed[i-1] == 0 && bed[i] == 0 && bed[i+1] == 0 {
			bed[i] = 1
			n--
		}
	}
	return n <= 0
}
