# LeetCode 643 子数组最大平均数 I
## 题目
给你一个由 n 个元素组成的整数数组 nums 和一个整数 k 。

请你找出平均数最大且 长度为 k 的连续子数组，并输出该最大平均数。

任何误差小于 10-5 的答案都将被视为正确答案。
## 示例
### 示例 1
输入：nums = [1,12,-5,-6,50,3], k = 4
输出：12.75
解释：最大平均数 (12-5-6+50)/4 = 51/4 = 12.75
### 示例 2
输入：nums = [5], k = 1
输出：5.00000
## 解题思路
用滑动窗口计算最大平均值。第一个窗口包含前k个值，累计sum，
后续每个窗口加入右侧的一个值，移除左侧的一个值，增量计算sum，始终更新maxSum
最后用maxSum/k
## 解法1
```go
//go
package p0643

type Solution1 struct{}

// var ErrInvalidK = errors.New("invalid k, k must be in [1, len(nums)]")
// 用滑动窗口 计算最大平均值
// 时间复杂度 O(N) 
// 空间复杂度 O(1)
func (s *Solution1) findMaxAverage(nums []int, k int) float64 {
  if k < 1 || k > len(nums) {
    // return 0, ErrInvalidK
    return 0
  }

  sum := 0
  for i := 0; i < k; i++ {
    sum += nums[i]
  }

  maxSum := sum
  length := len(nums)
  for i := k; i < length; i++ {
    sum += nums[i] - nums[i-k]
    maxSum = max(maxSum, sum)
  }
  return float64(maxSum) / float64(k)
}
```
## 解法 - rust
```rust
//rust
use crate::max_average::MaxAverage;
pub struct SlideWindow;

impl MaxAverage for SlideWindow {
  // 用滑动窗口 计算最大平均值
  // 时间复杂度 O(N)
  // 空间复杂度 O(1)
  fn find_max_average(nums: Vec<i32>, k: i32) -> f64 {
    let k: usize = k.try_into().expect("k must be non-negative");
    assert!(k >= 1, "k must be >= 1");
    assert!(k <= nums.len(), "k must be <= nums.len()");

    let mut sum: i32 = nums[..k].iter().sum();
    let mut max_sum = sum;
    for i in k..nums.len() {
      sum += nums[i] - nums[i - k];
      max_sum = max_sum.max(sum);
    }
    max_sum as f64 / k as f64
  }
}
```
