package p1657

type Solution3 struct{}

// word1长度为M，word2长度为N
// 时间复杂度 O(M+N)
// 空间复杂度 O(M+N)
func (s *Solution3) closeStrings(word1, word2 string) bool {
	if len(word1) != len(word2) {
		return false
	}
	// 转成 字符-频次 的map
	charFrequency1 := toCharFrequency(word1)
	charFrequency2 := toCharFrequency(word2)

	// 两个map长度应该相等，即两个字符串包含的字母种类数量相等
	if len(charFrequency1) != len(charFrequency2) {
		return false
	}
	// 两个map的key相等，即两个字符串包含的字母种类相同
	for k1 := range charFrequency1 {
		if _, exist := charFrequency2[k1]; !exist {
			return false
		}
	}

	// 删除频率相同的字母， 例如 a3b5 与 a5b3  删除频率3的a，b
	deleteByFrequencyEqual(charFrequency1, charFrequency2)

	// 如果频率也相同，那么最后两个map都为空
	return len(charFrequency1) == 0 && len(charFrequency2) == 0
}

func toCharFrequency(word string) map[byte]int {
	charFrequency := map[byte]int{}
	for i, length := 0, len(word); i < length; i++ {
		ch := word[i]
		charFrequency[ch]++
	}
	return charFrequency
}

func deleteByFrequencyEqual(charFreq1, charFreq2 map[byte]int) {
	frequencyChars2 := toFrequencyChars(charFreq2)
	for k1, v1 := range charFreq1 {
		if k2s, exist := frequencyChars2[v1]; exist && len(k2s) > 0 {
			delete(charFreq1, k1)
			k2 := k2s[0]
			delete(charFreq2, k2)
			frequencyChars2[v1] = k2s[1:]
		}
	}
}

func toFrequencyChars(charFreq map[byte]int) map[int][]byte {
	frequencyChars := map[int][]byte{}
	for k, v := range charFreq {
		frequencyChars[v] = append(frequencyChars[v], k)
	}
	return frequencyChars
}
