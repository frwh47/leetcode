# LeetCode 1456 定长子串中元音的最大数目
## 题目
给你字符串 s 和整数 k 。
请返回字符串 s 中长度为 k 的单个子字符串中可能包含的最大元音字母数。
英文中的 元音字母 为（a, e, i, o, u）。

## 示例
### 示例 1
输入：s = "abciiidef", k = 3
输出：3
解释：子字符串 "iii" 包含 3 个元音字母。

### 示例 2
输入：s = "aeiou", k = 2
输出：2
解释：任意长度为 2 的子字符串都包含 2 个元音字母。
## 解题思路
先计算出前k个字母组成的窗口中含有多少个元音，
然后向右滑动窗口，添加右边的一个元素，减掉左边的一个元素，更新最大元音个数

## 解法1
```go
package p1456

type Solution1 struct{}

// 先计算出前k个字母组成的窗口中含有多少个元音，
// 然后向右滑动窗口，添加右边的一个元素，减掉左边的一个元素，更新最大元音个数
// 时间复杂度 O(N)
// 空间复杂度 O(1)
func (sol *Solution1) maxVowels(s string, k int) int {
  n := len(s)
  if k < 1 || k > n {
    return 0
  }
  count := 0
  for i := 0; i < k; i++ {
    if isVowel(s[i]) {
      count++
    }
  }

  maxCount := count
  for i := k; i < n; i++ {
    if isVowel(s[i]) {
      count++
    }
    if isVowel(s[i-k]) {
      count--
    }
    maxCount = max(maxCount, count)
  }
  return maxCount
}

func isVowel(ch byte) bool {
  switch ch {
  case 'a', 'e', 'i', 'o', 'u', 'A', 'E', 'I', 'O', 'U':
    return true
  }
  return false
}
```

## 解法2
解题思路不变，局部优化。对于有限个数字母和元音，可以使用查表来代替方法，会更快一些

```go
package p1456

type Solution2 struct{}

// 用查表代替方法判断是否是元音，用空间换时间，速度更快
var vowelTable = [256]bool{
  'a': true, 'e': true, 'i': true, 'o': true, 'u': true,
  'A': true, 'E': true, 'I': true, 'O': true, 'U': true,
}

// 时间复杂度 O(N)
// 空间复杂度 O(1)
func (sol *Solution2) maxVowels(s string, k int) int {
  n := len(s)
  if k < 1 || k > n {
    return 0
  }
  count := 0
  for i := 0; i < k; i++ {
    if vowelTable[s[i]] {
      count++
    }
  }

  maxCount := count
  for i := k; i < n; i++ {
    if vowelTable[s[i]] {
      count++
    }
    if vowelTable[s[i-k]] {
      count--
    }
    maxCount = max(maxCount, count)
  }
  return maxCount
}
```
