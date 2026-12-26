package p1466

type Solution1 struct{}

// BFS
// 题目要我们保证每个城市都有路可以到达0点，我们试图反着从0点出发，看看能到哪些城市，不能到哪些城市
// 把每条有向边再补一个反向的有向边，realConns 和 fakeConns 合起来组成一张双向的图，可以通达任意城市
//   - realConns 与 connections边方向一致，key=目的地，values=出发地
//   - fakeConns 与 connections边方向相反，key=目的地，values=出发地
//   - 从 0 出发向外扩散，必走一部分 realConns 和/或 fakeConns，visited 防重复
//   - 先尝试走realConns 再尝试走fakeConns边，走fake边就是real缺少的边，changed++
//
// 时间复杂度 O(N)：每节点入队出队一次，每条边被看两次
// 空间复杂度 O(N)：两个邻接表共 2(n-1) 条边 + visited + 队列
func (s *Solution1) minReorder(n int, connections [][]int) int {
	// key=目的地，values=出发地
	realConns := make([][]int, n)
	fakeConns := make([][]int, n)
	for _, conn := range connections {
		from, to := conn[0], conn[1]
		// 存真实的连接， 这些 [from...] 可以到达 to
		realConns[to] = append(realConns[to], from)
		// 存虚拟的反向连接
		fakeConns[from] = append(fakeConns[from], to)
	}

	changed := 0
	queue := make([]int, 0, n)
	queue = append(queue, 0)
	visited := make([]bool, n)
	visited[0] = true

	for i := 0; i < len(queue); i++ {
		cur := queue[i]
		for _, from := range realConns[cur] {
			if !visited[from] {
				visited[from] = true
				queue = append(queue, from)
			}
		}
		for _, from := range fakeConns[cur] {
			if !visited[from] {
				visited[from] = true
				queue = append(queue, from)
				changed++
			}
		}
	}

	return changed
}
