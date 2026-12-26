package p0994

type Solution1 struct{}

// BFS
// 时间复杂度 O(M*N)  每个格子最多入队一次，出队业务操作O(1)
// 空间复杂度 O(M*N)  visited切片 + queue切片峰值
func (s *Solution1) orangesRotting(grid [][]int) int {
	if len(grid) == 0 || len(grid[0]) == 0 {
		return 0
	}
	directions := [4][2]int{{0, 1}, {0, -1}, {1, 0}, {-1, 0}}
	m, n := len(grid), len(grid[0])
	queue := make([]int, 0, m*n)
	visited := make([]bool, m*n)

	count1 := 0
	for r := 0; r < m; r++ {
		for c := 0; c < n; c++ {
			switch grid[r][c] {
			case 2:
				index := r*n + c
				queue = append(queue, index)
			case 1:
				count1++
			}
		}
	}

	times := 0
	for len(queue) > 0 {
		qn := len(queue)
		for i := 0; i < qn; i++ {
			idx := queue[i]
			r, c := idx/n, idx%n

			for _, dir := range directions {
				nr, nc := r+dir[0], c+dir[1]
				if 0 <= nr && nr < m && 0 <= nc && nc < n && grid[nr][nc] == 1 {
					index := nr*n + nc
					if !visited[index] {
						visited[index] = true
						queue = append(queue, index)
						count1--
					}
				}
			}
		}
		queue = queue[qn:]
		if len(queue) > 0 {
			times++
		}
	}

	if count1 > 0 {
		return -1
	}
	return times
}
