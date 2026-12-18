# LeetCode 443 压缩字符串
## 题目
给你一个字符数组 chars ，请使用下述算法压缩：
从一个空字符串 s 开始。对于 chars 中的每组 连续重复字符 ：
如果这一组长度为 1 ，则将字符追加到 s 中。
否则，需要向 s 追加字符，后跟这一组的长度。
压缩后得到的字符串 s 不应该直接返回 ，需要转储到字符数组 chars 中。需要注意的是，如果组长度为 10 或 10 以上，则在 chars 数组中会被拆分为多个字符。

请在 修改完输入数组后 ，返回该数组的新长度。
你必须设计并实现一个只使用常量额外空间的算法来解决此问题。
注意：数组中超出返回长度的字符无关紧要，应予忽略。

## 示例
输入：chars = ["a","b","b","c","c","c"]
输出：5
解释：分组是 "a"、"bb" 和 "ccc"，压缩为 "ab2c3"。
在原地修改输入数组之后，chars 的前 5 个字符应为 ["a","b","2","c","3"]。

## 解题思路
依次算出每个字母重复多少次，然后写入字母和次数

## 解法1
```go
// go
// 依次算出每个字母重复多少次，然后压缩写入
// 时间复杂度 O(N)
// 空间复杂度 O(1)
func compress(chars []byte) int {
  length := len(chars)
  writePos := 0
  for i := 0; i < length; {
    // 计算chars[i]字母重复多少次
    count := 0
    for j := i; j < length && chars[i] == chars[j]; j++ {
      count++
    }
    // 字母写入最终结果
    chars[writePos] = chars[i]
    writePos++
    // 次数大于1时写入重复次数
    if count > 1 {
      countString := strconv.Itoa(count)
      for k := 0; k < len(countString); k++ {
        chars[writePos] = countString[k]
        writePos++
      }
    }
    // 此字母处理完毕，准备下一个
    i += count
  }
  return writePos
}
```
