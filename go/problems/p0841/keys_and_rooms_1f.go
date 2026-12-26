package p0841

type Solution1F struct{}

// DFS 显示栈模拟递归，避免递归深度限制
// 时间复杂度 O(N+K) N是房间数，K是所有房间里的全部钥匙数
// 空间复杂度 O(N)
func (s *Solution1F) canVisitAllRooms(rooms [][]int) bool {
	n := len(rooms)
	if n < 2 {
		return true
	}
	visited := make([]bool, n)
	visited[0] = true
	visitedCount := 1
	stack := make([]int, 0, n)
	stack = append(stack, 0)

	for len(stack) > 0 && visitedCount < n {
		r := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		for _, k := range rooms[r] {
			if !visited[k] {
				// 入栈时标记，避免重复入栈
				visited[k] = true
				visitedCount++
				stack = append(stack, k)
			}
		}
	}
	return visitedCount == n
}
