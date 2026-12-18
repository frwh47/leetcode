package p0345

type Solution1 struct{}

// 双指针分别从两端找元音字母，两边都找到后交换，继续找继续交换，直到两个指针相遇
// str长度为N
// 时间复杂度 O(N)
// 空间复杂度 O(1)
func (s *Solution1) reverseVowels(str string) string {
	str2 := []byte(str)
	for i, j := 0, len(str2)-1; i < j; {
		if !isVowel(str2[i]) {
			i++
			continue
		}
		if !isVowel2(str2[j]) {
			j--
			continue
		}
		str2[i], str2[j] = str2[j], str2[i]
		i++
		j--
	}

	return string(str2)
}

func isVowel(ch byte) bool {
	switch ch {
	case 'a', 'e', 'i', 'o', 'u', 'A', 'E', 'I', 'O', 'U':
		return true
	}
	return false
}

func isVowel2(ch byte) bool {
	_, ok := vowels[ch]
	return ok
}

var vowels = map[byte]struct{}{
	'a': {}, 'e': {}, 'i': {}, 'o': {}, 'u': {},
	'A': {}, 'E': {}, 'I': {}, 'O': {}, 'U': {},
}
