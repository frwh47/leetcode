package p1768

import "strings"

type Solution1 struct{}

// 只能处理英文字符
func (s *Solution1) mergeAlternately(word1, word2 string) string {
	len1, len2 := len(word1), len(word2)
	var sb strings.Builder
	// 按字节预分配
	sb.Grow(len1 + len2)

	for i := 0; i < len1 || i < len2; i++ {
		if i < len1 {
			sb.WriteByte(word1[i])
		}
		if i < len2 {
			sb.WriteByte(word2[i])
		}
	}

	return sb.String()
}

func (s *Solution1) mergeAlternately2(word1, word2 string) string {
	// 转为 []rune, 按unicode字符来处理
	rune1, rune2 := []rune(word1), []rune(word2)
	len1, len2 := len(rune1), len(rune2)
	var sb strings.Builder
	sb.Grow(len(word1) + len(word2))

	for i := 0; i < len1 || i < len2; i++ {
		if i < len1 {
			sb.WriteRune(rune1[i])
		}
		if i < len2 {
			sb.WriteRune(rune2[i])
		}
	}
	return sb.String()
}
