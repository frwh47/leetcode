package p0394

import (
	"strconv"
)

type Solution1 struct{}

// 输入s的长度为N，输出字符串长度为M
// 时间复杂度 O(M)
// 空间复杂度 O(M)
func (so *Solution1) decodeString(s string) string {
	n := len(s)
	// 用栈存放结果字符串
	stack := make([]byte, 0, n)
	// 用slice临时存放待解码展开的片段
	segment := make([]byte, 0, n)

	for i := 0; i < n; i++ {
		if s[i] == ']' {
			// 找 [
			segmentStart := len(stack) - 1
			for segmentStart >= 0 && stack[segmentStart] != '[' {
				segmentStart--
			}
			if segmentStart < 0 {
				panic("error: miss [")
			}
			// 把这个片段从stack里复制出来，防止重复时被覆盖
			segment = append(segment[:0], stack[segmentStart+1:]...)

			// 找 k
			kStart := segmentStart - 1
			for kStart >= 0 && '0' <= stack[kStart] && stack[kStart] <= '9' {
				kStart--
			}
			k, err := strconv.Atoi(string(stack[kStart+1 : segmentStart]))
			if err != nil {
				panic("error: k is invalid")
			}
			// k和片段已经提出来了，把它们从stack里去掉
			stack = stack[:kStart+1]
			// 重k次，展开片段
			for j := 0; j < k; j++ {
				stack = append(stack, segment...)
			}
		} else {
			stack = append(stack, s[i])
		}
	}
	return string(stack)
}
