package p0151

type Solution12 struct{}

// 既然需要翻转，那就从后往前遍历，找到每一个单词的起始位置，写入newStr，每写一个单词加一个空格
// 时间复杂度 O(N)  扫描三次，一次trim，一次整体reverse，一次每个单词reverse
// 空间复杂度 O(N)  申请入参str一倍内存
func (s *Solution12) reverseWords(str string) string {
	slice := trim(str)
	length := len(slice)
	reverse(slice, 0, length-1)

	wordStart, wordEnd := 0, 0
	for wordEnd < length {
		if slice[wordStart] == ' ' {
			wordStart++
			wordEnd++
			continue
		}
		if slice[wordEnd] != ' ' {
			wordEnd++
			continue
		}
		reverse(slice, wordStart, wordEnd-1)
		wordStart = wordEnd
	}
	if wordStart < length {
		reverse(slice, wordStart, wordEnd-1)
	}
	return string(slice)
}

// 去掉首尾的空格，中间连续的多个空格缩减为一个空格
func trim(str string) []byte {
	oldSlice := []byte(str)
	length := len(oldSlice)
	newSlice := make([]byte, 0, length)
	wordStart, wordEnd := 0, 0
	for wordEnd < length {
		if oldSlice[wordStart] == ' ' {
			wordStart++
			wordEnd++
			continue
		}
		if oldSlice[wordEnd] != ' ' {
			wordEnd++
			continue
		}
		if len(newSlice) > 0 {
			newSlice = append(newSlice, ' ')
		}
		newSlice = append(newSlice, oldSlice[wordStart:wordEnd]...)
		wordStart = wordEnd + 1
		wordEnd++
	}
	if wordEnd > wordStart {
		if len(newSlice) > 0 {
			newSlice = append(newSlice, ' ')
		}
		newSlice = append(newSlice, oldSlice[wordStart:wordEnd]...)
	}
	return newSlice
}
