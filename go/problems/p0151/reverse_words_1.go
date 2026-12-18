package p0151

import "strings"

type Solution1 struct{}

func (s *Solution1) reverseWords(str string) string {
	words := []string{}
	wordStart, wordEnd, n := 0, 0, len(str)

	for wordEnd < n {
		if str[wordStart] == ' ' {
			wordStart++
			wordEnd++
			continue
		}
		if str[wordEnd] != ' ' {
			wordEnd++
			continue
		}
		words = append(words, str[wordStart:wordEnd])
		wordStart = wordEnd
	}
	if wordStart < wordEnd {
		words = append(words, str[wordStart:wordEnd])
	}

	for i, j := 0, len(words)-1; i < j; i, j = i+1, j-1 {
		words[i], words[j] = words[j], words[i]
	}
	return strings.Join(words, " ")
}
