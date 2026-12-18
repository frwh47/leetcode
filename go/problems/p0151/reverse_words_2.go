package p0151

import "strings"

type Solution2 struct{}

func (s *Solution2) reverseWords(str string) string {
	words := []string{}
	wordStart, wordEnd, length := 0, 0, len(str)
	for wordEnd < length {
		for wordStart < length && str[wordStart] == ' ' {
			wordStart++
		}
		if wordStart >= length {
			break
		}
		for wordEnd = wordStart; wordEnd < length && str[wordEnd] != ' '; {
			wordEnd++
		}
		words = append(words, str[wordStart:wordEnd])
		wordStart = wordEnd
	}

	for i, j := 0, len(words)-1; i < j; i, j = i+1, j-1 {
		words[i], words[j] = words[j], words[i]
	}
	return strings.Join(words, " ")
}
