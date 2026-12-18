package p1768

type mergeStringsAlternately interface {
	// word1, word2 只包含英文字符
	mergeAlternately(word1, word2 string) string

	// word1, word2 可能包含中文等unicode字符
	mergeAlternately2(word1, word2 string) string
}
