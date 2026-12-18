package p2390

type Solution1 struct{}

// 用slice模拟栈，从左往右遍历字符串，遇到*就出栈，非*就入栈
// 时间复杂度 O(N)
// 空间复杂度 O(N)
func (so *Solution1) removeStars(s string) string {
	n := len(s)
	stack := make([]byte, n)
	// 栈顶下标，永远指向下一次入栈的位置，top=0空栈
	top := 0
	for i := 0; i < n; i++ {
		if s[i] == '*' {
			if top > 0 {
				// 出栈
				top--
			}
		} else {
			// 入栈
			stack[top] = s[i]
			top++
		}
	}
	return string(stack[:top])
}
