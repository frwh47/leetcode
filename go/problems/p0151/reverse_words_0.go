package p0151

import "strings"

type Solution0 struct{}

// 借助strings.Fields方法分割单词，翻转后，再拼成字符串
// 时间复杂度 O(N)    遍历字符串两次
// 空间复杂度 O(N)    需要入参str两倍内存 words 和 返回结果
func (s *Solution0) reverseWords(str string) string {
	words := strings.Fields(str)

	for i, j := 0, len(words)-1; i < j; i, j = i+1, j-1 {
		words[i], words[j] = words[j], words[i]
	}

	return strings.Join(words, " ")
}
