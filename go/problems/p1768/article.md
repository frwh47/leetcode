## LeetCode 1768 交替合并字符串
## 题目

给你两个字符串 word1 和 word2 。请你从 word1 开始，通过交替添加字母来合并字符串。如果一个字符串比另一个字符串长，就将多出来的字母追加到合并后字符串的末尾。
返回 合并后的字符串 。

提示
word1 和 word2 由小写英文字母组成

## 解题思路

定义一个新的word，用一个下标指向word1和word2，依次把下标指向的字符写入新word，下标加1，继续写入，直到下标大于word1和word2的最大长度。注意因为word1和word2的长度可能不一致，在写入之前需要判断下标是否越界，再写入


## 解法1
``` golang

func mergeAlternately(word1, word2 string) string {
  len1, len2 := len(word1), len(word2)
  var sb strings.Builder
  // 按字节预分配
  sb.Grow(len1 + len2)

  for i := 0; i < len1 || i < len2; i++ {
    if i < len1 {
      sb.WriteByte(word1[i])
    }
    if i < len2 {
      sb.WriteByte(word2[i])
    }
  }

  return sb.String()
}
```
## 解法2
```
func mergeAlternately(word1, word2 string) string {
  len1, len2 := len(word1), len(word2)
  var sb strings.Builder
  // 按字节预分配
  sb.Grow(len1 + len2)
  i := 0

  // 交替写入
  for minLen := min(len1, len2); i < minLen; i++ {
    sb.WriteByte(word1[i])
    sb.WriteByte(word2[i])
  }

  // 如果word1 和 word2 长度不一致，写入长的部分
  for ; i < len1; i++ {
    sb.WriteByte(word1[i])
  }
  for ; i < len2; i++ {
    sb.WriteByte(word2[i])
  }
  return sb.String()
}
```
## 分析总结
```
word1和word2的长度分别为M和N
时间复杂度 O(M+N)
空间复杂度 O(M+N)

字符串的拼接操作用strings.Builder，按字计数预分配空间
```

## 进一步思考

如果题目中没有提示 word1 和 word2 由小写英文字母组成，那么我们需要按unicode来处理

``` golang
// go里用rune表示unicode字符，一个中文字符占三个字节，一个英文字母占一个字节

func mergeAlternately(word1, word2 string) string {
  // 转为 []rune, 按unicode字符来处理
  rune1, rune2 := []rune(word1), []rune(word2)
  len1, len2 := len(rune1), len(rune2)
  var sb strings.Builder
  sb.Grow(len(word1) + len(word2))

  for i := 0; i < len1 || i < len2; i++ {
    if i < len1 {
      sb.WriteRune(rune1[i])
    }
    if i < len2 {
      sb.WriteRune(rune2[i])
    }
  }
  return sb.String()
}
```

