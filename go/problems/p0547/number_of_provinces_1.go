package p0547

type Solution1 struct{}

// DFS
// 时间复杂度 O(N*N) 外层遍历 N 个节点，每个节点进入 visitRow 后扫描一整行（N 列）
// 空间复杂度 O(N)   visited切片+递归深度
func (s *Solution1) findCircleNum(isConnected [][]int) int {
	n := len(isConnected)
	if n < 2 {
		return n
	}
	visited := make([]bool, n)
	var visitRow func(row int)
	visitRow = func(row int) {
		for col, conn := range isConnected[row] {
			if conn == 1 && !visited[col] {
				// 先标记再探索，防止重复递归
				visited[col] = true
				visitRow(col)
			}
		}
	}

	provinces := 0
	for row, visit := range visited {
		if !visit {
			provinces++
			// 先标记再探索，防止重复递归
			visited[row] = true
			visitRow(row)
		}
	}

	return provinces
}
