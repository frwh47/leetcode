# LeetCode 1657 确定两个字符串是否接近
## 题目
如果可以使用以下操作从一个字符串得到另一个字符串，则认为两个字符串 接近 ：
操作 1：交换任意两个 现有 字符。
例如，abcde -> aecdb
操作 2：将一个 现有 字符的每次出现转换为另一个 现有 字符，并对另一个字符执行相同的操作。
例如，aacabb -> bbcbaa（所有 a 转化为 b ，而所有的 b 转换为 a ）
你可以根据需要对任意一个字符串多次使用这两种操作。

给你两个字符串，word1 和 word2 。如果 word1 和 word2 接近 ，就返回 true ；否则，返回 false 。
word1 和 word2 仅包含小写英文字母
## 示例
### 示例 1
输入：word1 = "abc", word2 = "bca"
输出：true
解释：2 次操作从 word1 获得 word2 。
执行操作 1："abc" -> "acb"
执行操作 1："acb" -> "bca"
### 示例 2
输入：word1 = "a", word2 = "aa"
输出：false
解释：不管执行多少次操作，都无法从 word1 得到 word2 ，反之亦然。
### 示例 3
输入：word1 = "cabbba", word2 = "abbccc"
输出：true
解释：3 次操作从 word1 获得 word2 。
执行操作 1："cabbba" -> "caabbb"
执行操作 2："caabbb" -> "baaccc"
执行操作 2："baaccc" -> "abbccc"

## 解题思路
根据题意，第一种变换是两个字母交换位置，字母的位置发生变化，字母没多也没少，字母的频次也没变
第二种变换是字符串里的两种字母互变，全部3个a和全部2个b互变，结果变为3个b和2个a，字母没多也没少，字母的频次互换。综合分析两个变换，可以发现变换前后 字母种类不变，但看频次，数值也不变。
根据这两个不变等式，我们可以把两个字符串变成字母频次map，然后对比key是否相同判断字母种类是否相同，对比value是否相同判断频次是否相同。相同则符合题意，两个字符串接近
## 解法1
```go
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

func toCharFrequency(word string) map[byte]int {
  charFrequency := map[byte]int{}
  for i, length := 0, len(word); i < length; i++ {
    ch := word[i]
    charFrequency[ch]++
  }
  return charFrequency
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
```
## 解法2
由于题目提示字符串中只包含英文小写字母，一个更巧妙的解法是用数组代替map。
26个小写英文字母用长度26的数组即可。如果还包含大写英文字母，由于大小写字母在ASCII码中不连续，数组长度需要定为58或者直接256

```go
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

```
