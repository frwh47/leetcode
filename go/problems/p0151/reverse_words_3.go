package p0151

type Solution3 struct{}

func (s *Solution3) reverseWords(str string) string {
	b := []byte(str)
	write, wordStart, wordEnd, length := 0, 0, 0, len(b)

	for wordEnd < length {
		for wordStart < length && b[wordStart] == ' ' {
			wordStart++
		}
		if wordStart >= length {
			break
		}
		wordEnd = wordStart
		for wordEnd < length && b[wordEnd] != ' ' {
			wordEnd++
		}
		if write > 0 {
			b[write] = ' '
			write++
		}
		reverse(b, wordStart, wordEnd-1)
		for i := wordStart; i < wordEnd; i++ {
			b[write] = b[i]
			write++
		}
		wordStart = wordEnd
	}
	reverse(b, 0, write-1)
	return string(b[:write])
}
