# LeetCode 724 寻找数组的中心下标
## 题目
给你一个整数数组 nums ，请计算数组的 中心下标 。
数组 中心下标 是数组的一个下标，其左侧所有元素相加的和等于右侧所有元素相加的和。
如果中心下标位于数组最左端，那么左侧数之和视为 0 ，因为在下标的左侧不存在元素。这一点对于中心下标位于数组最右端同样适用。
如果数组有多个中心下标，应该返回 最靠近左边 的那一个。
如果数组不存在中心下标，返回 -1 。
## 示例
### 示例 1
输入：nums = [1, 7, 3, 6, 5, 6]
输出：3
解释：
中心下标是 3 。
左侧数之和 sum = nums[0] + nums[1] + nums[2] = 1 + 7 + 3 = 11 ，
右侧数之和 sum = nums[4] + nums[5] = 5 + 6 = 11 ，二者相等。
### 示例 2
输入：nums = [1, 2, 3]
输出：-1
解释：
数组中不存在满足此条件的中心下标。
### 示例 3
输入：nums = [2, 1, -1]
输出：0
解释：
中心下标是 0 。
左侧数之和 sum = 0 ，（下标 0 左侧不存在元素），
右侧数之和 sum = nums[1] + nums[2] = 1 + -1 = 0 。

## 解题思路
从左到右依次计算出nums[i]左侧所有数字之和，存入leftSum数组
从右到左依次计算出nums[i]右侧所有数字之和，存入rightSum数组
查找leftSum[i] == rightSum[i], i就是结果 
## 解法1
```go
package p0724

type Solution1 struct{}

// 时间复杂度 O(N)
// 空间复杂度 O(N)
func (s *Solution1) pivotIndex(nums []int) int {
  n := len(nums)
  rightSum := make([]int, n)

  for i := n - 2; i >= 0; i-- {
    rightSum[i] = rightSum[i+1] + nums[i+1]
  }
  leftSum := 0
  for i := 0; i < n; i++ {
    if leftSum == rightSum[i] {
      return i
    }
    leftSum += nums[i]
  }
  return -1
}

```

## 解法2
省掉解法1中的leftSum和rightSum两个和数组
计算出nums数组中全部数字之和sum，
如果i是中心下标那么sum == leftSum + nums[i] + rightSum == 2 * leftSum + nums[i]
我们从左往右求leftSum，如果能满足这个等式，那么i就是中心下标
```go

package p0724

type Solution0 struct{}

// 时间复杂度 O(N)
// 空间复杂度 O(1)
func (s *Solution0) pivotIndex(nums []int) int {
  sum := 0
  for _, n := range nums {
    sum += n
  }

  leftSum := 0
  for i, n := range nums {
    if leftSum*2+n == sum {
      return i
    }
    leftSum += n
  }
  return -1
}

```
