package p0841

type Solution2 struct{}

// BFS
// 时间复杂度 O(N+K) N是房间数，K是所有房间里的全部钥匙数
// 空间复杂度 O(N) visited切片 + queue
func (s *Solution2) canVisitAllRooms(rooms [][]int) bool {
	n := len(rooms)
	if n < 2 {
		return true
	}
	visited := make([]bool, n)
	visited[0] = true
	visitedCount := 1
	queue := make([]int, 0, n)
	queue = append(queue, 0)

	for len(queue) > 0 && visitedCount < n {
		qn := len(queue)
		for i := 0; i < qn && visitedCount < n; i++ {
			r := queue[i]
			for _, k := range rooms[r] {
				if !visited[k] {
					// 入队时标记，避免重复入队
					visited[k] = true
					visitedCount++
					queue = append(queue, k)
				}
			}
		}
		queue = queue[qn:]
	}
	return visitedCount == n
}
