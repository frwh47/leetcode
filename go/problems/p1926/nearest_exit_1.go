package p1926

type Solution1 struct{}

// BFS
// 时间复杂度 O(M*N)
// 空间复杂度 O(M*N)
func (s *Solution1) nearestExit(maze [][]byte, entrance []int) int {
	if !inputIsValid(maze, entrance) {
		return -1
	}
	directions := [4][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}}
	m, n := len(maze), len(maze[0])
	er, ec := entrance[0], entrance[1]
	visited := make([]bool, m*n)
	visited[er*n+ec] = true
	queue := make([]int, 0, m*n)
	queue = append(queue, er*n+ec)
	step := 0
	for len(queue) > 0 {
		qn := len(queue)
		for i := 0; i < qn; i++ {
			point := queue[i]
			r, c := point/n, point%n
			if isExit(maze, r, c, entrance) {
				return step
			}
			for _, dir := range directions {
				nr, nc := r+dir[0], c+dir[1]
				index := nr*n + nc
				if isSpace(maze, nr, nc) && !visited[index] {
					visited[index] = true
					queue = append(queue, index)
				}
			}
		}
		queue = queue[qn:]
		step++
	}
	return -1
}

func isExit(maze [][]byte, r, c int, entrance []int) bool {
	m, n := len(maze), len(maze[0])
	ret := isSpace(maze, r, c)
	ret = ret && (0 == r || r == m-1 || 0 == c || c == n-1)
	ret = ret && (r != entrance[0] || c != entrance[1])
	return ret
}

func isSpace(maze [][]byte, r, c int) bool {
	return isValidCell(maze, r, c) && maze[r][c] == '.'
}

func inputIsValid(maze [][]byte, entrance []int) bool {
	if len(maze) == 0 || len(maze[0]) == 0 || len(entrance) < 2 {
		return false
	}
	r, c := entrance[0], entrance[1]
	return isValidCell(maze, r, c)
}

func isValidCell(maze [][]byte, r, c int) bool {
	if len(maze) == 0 || len(maze[0]) == 0 {
		return false
	}
	m, n := len(maze), len(maze[0])
	return 0 <= r && r < m && 0 <= c && c < n
}
