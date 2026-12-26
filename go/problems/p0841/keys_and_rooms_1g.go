package p0841

type Solution1g struct{}

// DFS 递归
// 时间复杂度 O(N+K) N是房间数，K是所有房间里的全部钥匙数
// 空间复杂度 O(N)
func (s *Solution1g) canVisitAllRooms(rooms [][]int) bool {
	n := len(rooms)
	if n < 2 {
		return true
	}
	visited := make([]bool, n)
	visited[0] = true
	return visitRoom1(rooms, visited, 0) == n
}

func visitRoom1(rooms [][]int, visited []bool, r int) int {
	visitedCount := 1
	for _, k := range rooms[r] {
		if !visited[k] {
			visited[k] = true
			visitedCount += visitRoom1(rooms, visited, k)
		}
	}
	return visitedCount
}
