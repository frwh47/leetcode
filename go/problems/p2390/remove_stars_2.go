package p2390

type Solution2 struct{}

// 时间复杂度 O(N)
// 空间复杂度 O(N)
func (so *Solution2) removeStars(s string) string {
	n := len(s)
	// 预分配了空间，但是len=0，需要用append追加数据
	stack := make([]byte, 0, n)
	for i := 0; i < n; i++ {
		if s[i] == '*' {
			sn := len(stack)
			if sn > 0 {
				// 出栈
				stack = stack[:sn-1]
			}
		} else {
			// 入栈
			stack = append(stack, s[i])
		}
	}
	return string(stack)
}
