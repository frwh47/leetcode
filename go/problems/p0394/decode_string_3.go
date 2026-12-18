package p0394

import "strings"

type Solution3 struct{}

type frame struct {
	k      int
	preStr string
}

// 输入s的长度为N，输出字符串长度为M，M大于等于N
// 时间复杂度 O(M)
// 空间复杂度 O(M)
func (so *Solution3) decodeString(s string) string {
	n := len(s)
	stack := make([]frame, n)
	segment := ""
	k := 0
	for i := 0; i < n; i++ {
		ch := s[i]
		switch {
		case '0' <= ch && ch <= '9':
			k = k*10 + int(ch-'0')
		case ch == '[':
			stack = append(stack, frame{k: k, preStr: segment})
			k = 0
			segment = ""
		case ch == ']':
			f := stack[len(stack)-1]
			stack = stack[:len(stack)-1]
			segment = f.preStr + strings.Repeat(segment, f.k)
		default:
			segment += string(ch)
		}
	}
	return segment
}
