package p0547

type Solution2 struct{}

// BFS
// 时间复杂度 O(N*N) 每个节点（城市）至多入队出队一次，每次出队扫描一整行（N 列）
// 空间复杂度 O(N)   visited切片+queue切片
func (s *Solution2) findCircleNum(isConnected [][]int) int {
	n := len(isConnected)
	if n < 2 {
		return n
	}

	provinces := 0
	visited := make([]bool, n)
	for r, visit := range visited {
		if visit {
			continue
		}
		provinces++
		// BFS
		visited[r] = true
		queue := make([]int, 0, n)
		queue = append(queue, r)
		for len(queue) > 0 {
			// 这里不需要分层，依次出队即可
			row := queue[0]
			queue = queue[1:]
			for col, conn := range isConnected[row] {
				if conn == 1 && !visited[col] {
					// 先标记后探索
					visited[col] = true
					queue = append(queue, col)
				}
			}
		}
	}
	return provinces
}
