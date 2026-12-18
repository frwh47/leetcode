## LeetCode 1071 字符串的最大公因子
## 题目
对于字符串 s 和 t，只有在 s = t + t + t + ... + t + t（t 自身连接 1 次或多次）时，我们才认定 “t 能除尽 s”。

给定两个字符串 str1 和 str2 。返回 最长字符串 x，要求满足 x 能除尽 str1 且 x 能除尽 str2 。

## 示例
### 示例 1
输入：str1 = "ABCABC", str2 = "ABC"

输出："ABC"

### 示例 2
输入：str1 = "ABABAB", str2 = "ABAB"

输出："AB"

### 示例 3
输入：str1 = "ABCD", str2 = "AB"

输出：""

## 解题思路
根据题意，我们先求出str1长度和str2长度的最大公因子gcd长度，再从str1里截取前gcd长度的子串t，再分别验证str1和str2是否是由多个t组成的

## 解法1
``` golang

// str1长度为N，str2长度为M
// 时间复杂度 O(N+M)
// 空间复杂度 O(gcd(N,M))
func gcdOfStrings(str1, str2 string) string {
  g := gcd(len(str1), len(str2))
  sub := str1[:g]

  if check2(str2, sub) && check(str1, sub) {
    return sub
  }
  return ""
}

// 辗转相除法 求最大公因子
func gcd(a, b int) int {
  for b != 0 {
    a, b = b, a%b
  }
  return a
}

func check(word, sub string) bool {
  lenWord := len(word)
  lenSub := len(sub)
  if lenSub <= 0 || lenWord < lenSub || lenWord%lenSub != 0 {
    return false
  }

  for i, j := 0, 0; i < lenWord; i++ {
    if j < lenSub {
      if word[i] != sub[j] {
        return false
      }
      j++
    } else {
      j = 0
      i--
    }
  }
  return true
}

// 使用Repeat方法 简化代码
func check2(word, sub string) bool {
  lenWord := len(word)
  lenSub := len(sub)
  if lenSub <= 0 || lenWord < lenSub || lenWord%lenSub != 0 {
    return false
  }

  return word == strings.Repeat(sub, lenWord/lenSub)
}
```
## 解法2
```
// 如果str1由x个t组成，str2由y个t组成，那么str1+str2==str2+str1
// t是公因子，t的最大长度就是gcd
// 这个解法代码非常简洁，虽然性能略有下降，从可读性等多方面综合衡量，还是最推荐的方案
// str1长度为N，str2长度为M
// 时间复杂度 O(N+M)
// 空间复杂度 O(N+M)
func gcdOfStrings(str1, str2 string) string {
  if str1+str2 != str2+str1 {
    return ""
  }
  g := gcd(len(str1), len(str2))
  return str1[:g]
}
```


