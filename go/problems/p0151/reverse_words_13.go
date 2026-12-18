package p0151

type Solution13 struct{}

// 先遍历一遍做trim，同时翻转每个单词，最后翻转整个字符串
// 时间复杂度 O(N)  扫描两次，一次trim加单词翻转，一次整体翻转
// 空间复杂度 O(N)  申请入参str一倍内存
func (s *Solution13) reverseWords(str string) string {
	slice := []byte(str)
	length := len(slice)

	// strWrite 指示字符串下一个写入位置
	// wordStart 指示单词的首字母位置，wordEnd 指示单词的尾字母位置
	strWrite, wordStart, wordEnd := 0, 0, 0
	for wordEnd < length {
		// 找单词首字母
		if str[wordStart] == ' ' {
			wordStart++
			wordEnd++
			continue
		}
		// 找单词尾字母
		if str[wordEnd] != ' ' {
			// 写入trim后结果
			if strWrite < wordEnd {
				slice[strWrite] = str[wordEnd]
			}
			wordEnd++
			strWrite++
			continue
		}
		// 翻转单词
		reverse(slice, strWrite-wordEnd+wordStart, strWrite-1)
		// 单词后加一个空格
		if strWrite < length {
			slice[strWrite] = ' '
			strWrite++
		}
		// 重置wordStart，准备开始找下一个单词
		wordStart = wordEnd
	}

	// 去掉字符串结尾的空格
	if strWrite > 0 && slice[strWrite-1] == ' ' {
		strWrite--
	}
	// 翻转最后一个单词，如果原字符串尾部没有空格，会出现此情况
	if wordStart < wordEnd {
		reverse(slice, strWrite-wordEnd+wordStart, strWrite-1)
	}
	// 翻转整个字符串
	reverse(slice, 0, strWrite-1)

	return string(slice[:strWrite])
}

// 翻转数组区间[start, end]，包含start和end 下标
func reverse(array []byte, start, end int) {
	if !(0 <= start && start <= end && end < len(array)) {
		return
	}
	for start < end {
		array[start], array[end] = array[end], array[start]
		start++
		end--
	}
}
