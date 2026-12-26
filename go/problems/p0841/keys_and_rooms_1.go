package p0841

type Solution1 struct{}

// DFS 函数值+闭包 递归
// 时间复杂度 O(N+K) N是房间数，K是所有房间里的全部钥匙数
// 空间复杂度 O(N) visited切片 + 最坏递归栈
func (s *Solution1) canVisitAllRooms(rooms [][]int) bool {
	n := len(rooms)
	if n < 2 {
		return true
	}
	visited := make([]bool, n)
	visited[0] = true
	visitedCount := 1

	var visitRoom func(r int)
	visitRoom = func(r int) {
		keys := rooms[r]
		for _, k := range keys {
			if !visited[k] {
				visited[k] = true
				visitedCount++
				visitRoom(k)
			}
		}
	}
	visitRoom(0)
	return visitedCount == n
}
