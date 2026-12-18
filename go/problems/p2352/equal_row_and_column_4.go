package p2352

type Solution4 struct{}

// 依据题意，用每一行与每一列去比较
// 时间复杂度O(N*N*N)
// 空间复杂度 O(1)
func (s *Solution4) equalPairs(grid [][]int) int {
	n := len(grid)
	if n < 1 || n != len(grid[0]) {
		return 0
	}

	count := 0
	for r := 0; r < n; r++ {
		for c := 0; c < n; c++ {
			equal := 1
			for k := 0; k < n; k++ {
				if grid[r][k] != grid[k][c] {
					equal = 0
					break
				}
			}
			count += equal
		}
	}
	return count
}
