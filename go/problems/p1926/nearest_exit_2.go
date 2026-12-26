package p1926

type Solution2 struct{}

// BFS 修改入参，省了visited，有副作用
// 时间复杂度 O(M*N)
// 空间复杂度 O(M*N)
func (s *Solution2) nearestExit(maze [][]byte, entrance []int) int {
	if !inputIsValid(maze, entrance) {
		return -1
	}
	directions := [4][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}}
	m, n := len(maze), len(maze[0])
	er, ec := entrance[0], entrance[1]
	queue := make([]int, 0, m*n)
	queue = append(queue, er*n+ec)
	maze[er][ec] = 'V'
	step := 0
	for len(queue) > 0 {
		qn := len(queue)
		for i := 0; i < qn; i++ {
			point := queue[i]
			r, c := point/n, point%n
			if isExit2(maze, r, c, entrance) {
				return step
			}
			for _, dir := range directions {
				nr, nc := r+dir[0], c+dir[1]
				if isValidCell(maze, nr, nc) && maze[nr][nc] == '.' {
					maze[nr][nc] = 'V'
					index := nr*n + nc
					queue = append(queue, index)
				}
			}
		}
		queue = queue[qn:]
		step++
	}
	return -1
}

func isExit2(maze [][]byte, r, c int, entrance []int) bool {
	m, n := len(maze), len(maze[0])
	ret := maze[r][c] == 'V'
	ret = ret && (0 == r || r == m-1 || 0 == c || c == n-1)
	ret = ret && (r != entrance[0] || c != entrance[1])
	return ret
}
