package p0151

type Solution11 struct{}

// 从后往前遍历，找到每一个单词的起始位置，写入newStr，每写一个单词加一个空格
// 时间复杂度 O(N)    遍历字符串一次
// 空间复杂度 O(N)    申请入参str两倍内存, oldStr 和 newStr
func (s *Solution11) reverseWords(str string) string {
	oldStr := []byte(str)
	length := len(oldStr)
	newStr := make([]byte, 0, length)

	// 从后往前遍历
	wordStart, wordEnd := length-1, length-1
	for wordStart >= 0 {
		// 遇到空格wordStart和wordEnd继续向前找，遇到字母就是单词尾字母wordEnd停下
		if oldStr[wordEnd] == ' ' {
			wordEnd--
			wordStart--
			continue
		}
		// 继续向前找单词首字母，遇到空格wordStart停下
		if oldStr[wordStart] != ' ' {
			wordStart--
			continue
		}
		// 把这个单词写入结果字符串
		newStr = append(newStr, oldStr[wordStart+1:wordEnd+1]...)
		newStr = append(newStr, ' ')
		// 重置起点，继续向前搜索
		wordEnd = wordStart
	}
	if wordEnd >= 0 {
		// 字符串中第一个单词前没有空格，此时wordStart=-1循环已经结束
		newStr = append(newStr, oldStr[wordStart+1:wordEnd+1]...)
	} else if len(newStr) > 0 {
		// 如果字符串头部有空格，那么循环中已经处理完所有单词，但是新字符串里可能多append了一个空格，去掉
		newStr = newStr[:len(newStr)-1]
	}

	return string(newStr)
}
