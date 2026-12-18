package p1768

import "strings"

type Solution0 struct{}

func (s *Solution0) mergeAlternately(word1, word2 string) string {
	len1, len2 := len(word1), len(word2)
	var sb strings.Builder
	// 按字节预分配
	sb.Grow(len1 + len2)
	i := 0

	// 交替写入
	for minLen := min(len1, len2); i < minLen; i++ {
		sb.WriteByte(word1[i])
		sb.WriteByte(word2[i])
	}

	// 如果word1 和 word2 长度不一致，写入长的部分
	for ; i < len1; i++ {
		sb.WriteByte(word1[i])
	}
	for ; i < len2; i++ {
		sb.WriteByte(word2[i])
	}
	return sb.String()
}

func (s *Solution0) mergeAlternately2(word1, word2 string) string {
	rune1, rune2 := []rune(word1), []rune(word2)
	len1, len2 := len(rune1), len(rune2)
	var sb strings.Builder
	sb.Grow(len(word1) + len(word2))
	i := 0

	for minLen := min(len1, len2); i < minLen; i++ {
		sb.WriteRune(rune1[i])
		sb.WriteRune(rune2[i])
	}

	for ; i < len1; i++ {
		sb.WriteRune(rune1[i])
	}
	for ; i < len2; i++ {
		sb.WriteRune(rune2[i])
	}
	return sb.String()
}
