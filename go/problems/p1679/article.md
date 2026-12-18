# LeetCode 1679 K和数对的最大数目
## 题目
给你一个整数数组 nums 和一个整数 k 。
每一步操作中，你需要从数组中选出和为 k 的两个整数，并将它们移出数组。
返回你可以对数组执行的最大操作数。
## 示例
### 示例 1
输入：nums = [1,2,3,4], k = 5
输出：2
解释：开始时 nums = [1,2,3,4]：
- 移出 1 和 4 ，之后 nums = [2,3]
- 移出 2 和 3 ，之后 nums = []
不再有和为 5 的数对，因此最多执行 2 次操作。
### 示例 2
输入：nums = [3,1,3,4,3], k = 6
输出：1
解释：开始时 nums = [3,1,3,4,3]：
- 移出前两个 3 ，之后nums = [1,4,3]
不再有和为 6 的数对，因此最多执行 1 次操作。
## 解题思路
一种解法是，先对nums排序，再使用双指针从左右两端向中间搜索和。如果两数和比目标小，左下标加1，使和变大；如果两数和比目标大，右下标减1，使和变小；如果两数和等于目标，count加1，左下标加1，右下标减1，继续搜索，直到两个下标相遇

## 解法1
```go

package p1679

import (
  "sort"
)

type Solution2 struct{}

// 先排序，用双下标寻找两数和
// 时间复杂度 O(N*logN)  go v1.19+用的是pdqsort，快排的改进 O(N*logN)
// 空间复杂度 O(logN)  pdqsort 时间复杂度 O(logN)
func (s *Solution2) maxOperations(nums []int, k int) int {
  sort.Ints(nums)
  count := 0
  for left, right := 0, len(nums)-1; left < right; {
    sum := nums[left] + nums[right]
    if sum < k {
      left++
    } else if sum == k {
      left++
      right--
      count++
    } else {
      right--
    }
  }
  return count
}
```
## 解法2
```go
package p1679

type Solution1 struct{}

// a+b=k, 我们遇到a 在map里找有没有b，即k-a，找到就发现1对，map[k-a]-- 。
// 如果map里没找到k-a，那么把a存入map[a]++ ；后续遇到b，就在map里找 k-b，即a，map[a],找到就发现1对
// go 里对于map[int]int   v, ok := map[a] 如果map里没有a，那么v=0, ok=false 如果map里有a，那么 ok=true
// 时间复杂度 O(N)
// 空间复杂度 O(N)
func (s *Solution1) maxOperations(nums []int, k int) int {
  count := 0
  frequency := make(map[int]int)
  for _, n := range nums {
    if frequency[k-n] > 0 {
      count++
      frequency[k-n]--
    } else {
      frequency[n]++
    }
  }
  return count
}

```
