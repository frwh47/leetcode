# LeetCode 151 反转字符串中的单词
## 题目
给你一个字符串 s ，请你反转字符串中 单词 的顺序。
单词 是由非空格字符组成的字符串。s 中使用至少一个空格将字符串中的 单词 分隔开。
返回 单词 顺序颠倒且 单词 之间用单个空格连接的结果字符串。

注意：输入字符串 s中可能会存在前导空格、尾随空格或者单词间的多个空格。返回的结果字符串中，单词间应当仅用单个空格分隔，且不包含任何额外的空格。

## 示例
### 示例 1
输入：s = "the sky is blue"
输出："blue is sky the"
### 示例 2
输入：s = "  hello world  "
输出："world hello"
解释：反转后的字符串中不能存在前导空格和尾随空格。
### 示例 3
输入：s = "a good   example"
输出："example good a"
解释：如果两个单词间有多余的空格，反转后的字符串需要将单词间的空格减少到仅有一个。

## 解题思路
此题有多种解法，解题思路请看具体解法
## 解法1
```go

// 从后往前遍历，找到每一个单词的起始位置，写入newStr，每写一个单词加一个空格
// 时间复杂度 O(N)    遍历字符串一次
// 空间复杂度 O(N)    申请入参str两倍内存 oldStr, newStr
func reverseWords(str string) string {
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
```
## 解法2

```go

// 先遍历一遍做trim，同时翻转每个单词，最后翻转整个字符串
// 时间复杂度 O(N)  扫描两次，一次trim加单词翻转，一次整体翻转
// 空间复杂度 O(N)  申请入参str一倍内存
func reverseWords(str string) string {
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
```

## 解法3
```go

// 借助strings.Fields方法分割单词，翻转后，再拼成字符串
// 时间复杂度 O(N)    遍历字符串两次
// 空间复杂度 O(N)    需要入参str两倍内存 words 和 返回结果
func reverseWords(str string) string {
  words := strings.Fields(str)

  for i, j := 0, len(words)-1; i < j; i, j = i+1, j-1 {
    words[i], words[j] = words[j], words[i]
  }

  return strings.Join(words, " ")
}
```

