# LeetCode 2215 找出两数组的不同
## 题目
给你两个下标从 0 开始的整数数组 nums1 和 nums2 ，请你返回一个长度为 2 的列表 answer ，其中：
answer[0] 是 nums1 中所有 不 存在于 nums2 中的 不同 整数组成的列表。
answer[1] 是 nums2 中所有 不 存在于 nums1 中的 不同 整数组成的列表。
注意：列表中的整数可以按 任意 顺序返回。

## 示例
### 示例 1
输入：nums1 = [1,2,3,3], nums2 = [2,4,6]
输出：[[1,3],[4,6]]

## 解题思路
用双重循环遍历两个数组可以找出不同，时间复杂度O(M*N)比较高
我们可以先把数组转换成set，再循环两个set分别找出不同，时间复杂度O(M+N)
## 解法
```go
package p2215

type Solution1 struct{}

// nums1长度为M，nums2长度为N
// 时间复杂度 O(M+N)
// 空间复杂度 O(M+N)
func (s *Solution1) findDifference(nums1 []int, nums2 []int) [][]int {
  set1 := toSet(nums1)
  set2 := toSet(nums2)

  diff := [][]int{{}, {}}
  for k := range set1 {
    // 在set1中不在set2中
    if _, exist := set2[k]; !exist {
      diff[0] = append(diff[0], k)
    }
  }
  for k := range set2 {
    // 在set2中不在set1中
    if _, exist := set1[k]; !exist {
      diff[1] = append(diff[1], k)
    }
  }
  return diff
}

func toSet(nums []int) map[int]struct{} {
  // go里用value为struct{}的map来实现set
  set := map[int]struct{}{}
  for _, n := range nums {
    set[n] = struct{}{}
  }
  return set
}

```
