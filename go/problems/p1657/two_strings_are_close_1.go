package p1657

import "sort"

type Solution1 struct{}

func (s *Solution1) closeStrings(word1, word2 string) bool {
	if len(word1) != len(word2) {
		return false
	}
	const LENGTH = 26
	freq1 := make([]int, LENGTH)
	freq2 := make([]int, LENGTH)

	// 字符串转化成字母频率
	for i := len(word1) - 1; i >= 0; i-- {
		freq1[word1[i]-'a']++
		freq2[word2[i]-'a']++
	}

	// 判断字母种类是否相同
	for i := 0; i < LENGTH; i++ {
		// 两个串应该同时有某个字母，或者同时没有某个字母
		if (freq1[i] == 0) != (freq2[i] == 0) {
			return false
		}
	}

	sort.Ints(freq1)
	sort.Ints(freq2)
	// 判断频率是否相同
	for i := 0; i < LENGTH; i++ {
		if freq1[i] != freq2[i] {
			return false
		}
	}
	return true
}
