package p0394

import "strings"

type Solution2 struct{}

// 输入s的长度为N，输出字符串长度为M，M大于等于N
// 时间复杂度 O(M)
// 空间复杂度 O(M)
func (so *Solution2) decodeString(s string) string {
	n := len(s)
	kStack := make([]int, n)
	preStrStack := make([]string, n)
	// 当前[]内容
	segment := ""
	tmpK := 0
	for i := 0; i < n; i++ {
		ch := s[i]
		switch {
		case '0' <= ch && ch <= '9':
			tmpK = tmpK*10 + int(ch-'0')
		case ch == '[':
			kStack = append(kStack, tmpK)
			preStrStack = append(preStrStack, segment)
			tmpK = 0
			segment = ""
		case ch == ']':
			k := kStack[len(kStack)-1]
			kStack = kStack[:len(kStack)-1]
			preStr := preStrStack[len(preStrStack)-1]
			preStrStack = preStrStack[:len(preStrStack)-1]
			segment = preStr + strings.Repeat(segment, k)
		default:
			segment += string(ch)
		}
	}
	return segment
}
