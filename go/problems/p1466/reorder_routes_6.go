package p1466

type Solution6 struct{}

// too slow
// 时间复杂度 O(N*N)
// 空间复杂度 O(N*N)
func (s *Solution6) minReorder(n int, connections [][]int) int {
	queue := make([][]int, 0, n)
	visited := make([]bool, n)
	visited[0] = true
	changed := 0

	var checkConn func(conn []int) bool
	checkConn = func(conn []int) bool {
		from := conn[0]
		to := conn[1]
		if visited[to] {
			visited[from] = true
			return true
		}
		if visited[from] {
			changed++
			visited[to] = true
			return true
		}
		return false
	}

	for _, conn := range connections {
		if !checkConn(conn) {
			queue = append(queue, conn)
		}
	}

	for len(queue) > 0 {
		conn := queue[0]
		if !checkConn(conn) {
			queue = append(queue, conn)
		}
		queue = queue[1:]
	}

	return changed
}
