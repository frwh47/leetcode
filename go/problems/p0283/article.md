# LeetCode 283 移动零

## 题目
给定一个数组 nums，编写一个函数将所有 0 移动到数组的末尾，同时保持非零元素的相对顺序。

请注意 ，必须在不复制数组的情况下原地对数组进行操作。
## 示例
### 示例 1
输入: nums = [0,1,0,3,12]
输出: [1,3,12,0,0]

## 解题思路
使用读写两个下标，初始都指向0位置；读到数字0时读下标加1继续读下一个数；读到数字非0时，读写下标指向的数字交换，读写下标都加1继续，直到结束。
如果数组中有零，读下标会先于写下标达到末尾；如果数组中没有零，读下标和写下标会一起到达末尾

## 解法1
```go
package p0283

// 为了使用同一套单元测试，测试多种不同解法，给每个解法增加一个struct
type Solution1 struct{}

// 代码未简化
// 时间复杂度 O(N)
// 空间复杂度 O(1)
func (s *Solution1) moveZeroes(nums []int) {
  length := len(nums)
  // 两个下标，一个负责读指向当前正在读的位置，一个负责写指向下一个写入的位置
  // 读下标与写下标，如果有零那么读下标走的快先到达结尾，如果没有零那么两个下标一起到达结尾
  for read, write := 0, 0; read < length; {
    if nums[read] == 0 {
      read++
    } else {
      // 不是0，与前面的0交换
      if read != write {
        nums[read], nums[write] = nums[write], nums[read]
      }
      write++
      read++
    }
  }
}

```
## 解法2
与解法1 思路一致，代码更简洁
```go
package p0283

type Solution2 struct{}

// 时间复杂度 O(N)
// 空间复杂度 O(1)
func (s *Solution2) moveZeroes(nums []int) {
  write := 0
  for read := range nums {
    if nums[read] != 0 {
      if read != write {
        nums[read], nums[write] = nums[write], nums[read]
      }
      write++
    }
  }
}
```
## 附上 单元测试
```go
package p0283

import (
  "slices"
  "testing"
)

func AssertSliceEqual[S ~[]E, E comparable](t *testing.T, obj any, expected, actual S) {
  if !slices.Equal(expected, actual) {
    t.Errorf("%s %T not equal\n expected: %v\n   actual: %v\n", t.Name(), obj, expected, actual)
  }
}

func TestMoveZeroes_1(t *testing.T) {
  for _, s := range solutions() {
    nums := []int{1, 0, 2, 0, 3, 4, 0, 5}
    expected := []int{1, 2, 3, 4, 5, 0, 0, 0}
    s.moveZeroes(nums)
    AssertSliceEqual(t, s, expected, nums)

    nums = []int{0, 0, 3, 4, 5, 0}
    expected = []int{3, 4, 5, 0, 0, 0}
    s.moveZeroes(nums)
    AssertSliceEqual(t, s, expected, nums)
  }
}

func TestMoveZeroes_2(t *testing.T) {
  for _, s := range solutions() {
    nums := []int{1, 2, 3, 4, 5}
    expected := []int{1, 2, 3, 4, 5}
    s.moveZeroes(nums)
    AssertSliceEqual(t, s, expected, nums)

    nums = []int{0, 0, 0}
    expected = []int{0, 0, 0}
    s.moveZeroes(nums)
    AssertSliceEqual(t, s, expected, nums)

    nums = []int{}
    expected = []int{}
    s.moveZeroes(nums)
    AssertSliceEqual(t, s, expected, nums)

    nums = nil
    expected = nil
    s.moveZeroes(nums)
    AssertSliceEqual(t, s, expected, nums)
  }
}

func solutions() []moveZeroes {
  return []moveZeroes{
    &Solution1{}, &Solution2{},
  }
}

```
