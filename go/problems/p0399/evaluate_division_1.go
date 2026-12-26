package p0399

type Solution1 struct{}

// DFS
// 时间复杂度 O(M*N) equations长度=M，queries长度=N , N 次查询 × 每次 DFS 最坏 O(M)
// 空间复杂度 O(M) memo 2M 条边 + visited O(M) + 递归栈 O(M)
func (s *Solution1) calcEquation(equations [][]string, values []float64, queries [][]string) []float64 {
	memo := make(map[string]map[string]float64, 2*len(equations))
	for i, e := range equations {
		a, b := e[0], e[1]
		if memo[a] == nil {
			memo[a] = map[string]float64{}
		}
		if memo[b] == nil {
			memo[b] = map[string]float64{}
		}
		memo[a][b] = values[i]
		memo[b][a] = 1.0 / values[i]
	}

	visited := make(map[string]bool, len(memo))
	result := make([]float64, len(queries))
	for i, q := range queries {
		a, b := q[0], q[1]
		if memo[a] == nil || memo[b] == nil {
			result[i] = -1.0
			continue
		}
		if a == b {
			result[i] = 1.0
			continue
		}
		visited[a] = true
		result[i] = dfsCalc(a, b, memo, visited)
		visited[a] = false
	}
	return result
}

func dfsCalc(a, b string, memo map[string]map[string]float64, visited map[string]bool) float64 {
	if v, ok := memo[a][b]; ok {
		return v
	}
	for k, v := range memo[a] {
		if visited[k] {
			continue
		}
		visited[k] = true
		val := v * dfsCalc(k, b, memo, visited)
		visited[k] = false
		if val >= 0 {
			return val
		}
	}
	return -1.0
}
