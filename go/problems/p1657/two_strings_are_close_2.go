package p1657

import "sort"

type Solution2 struct{}

// word1长度为M，word2长度为N
// 时间复杂度 O(M+N)
// 空间复杂度 O(M+N)
// 虽然函数里使用了排序，但是需要排序的数组长度是字母种类，
// 当M很大时重复会很多，字母种类固定不会随之变化很大，所以当做常数
func (s *Solution2) closeStrings(word1, word2 string) bool {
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

	// 两个map的value是否相等，即出现频率是否相同
	frequency1 := valueToArray(charFrequency1)
	frequency2 := valueToArray(charFrequency2)
	for i := 0; i < len(frequency1); i++ {
		if frequency1[i] != frequency2[i] {
			return false
		}
	}
	return true
}

// value数组排过序后返回
func valueToArray(charFreq map[byte]int) []int {
	values := make([]int, len(charFreq))
	for _, v := range charFreq {
		values = append(values, v)
	}
	sort.Ints(values)
	return values
}
