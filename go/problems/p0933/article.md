# LeetCode 933 最近的请求次数
## 题目
写一个 RecentCounter 类来计算特定时间范围内最近的请求。
请你实现 RecentCounter 类：
RecentCounter() 初始化计数器，请求数为 0 。
int ping(int t) 在时间 t 添加一个新请求，其中 t 表示以毫秒为单位的某个时间，然后返回在包含范围 [t - 3000, t] 内发生的请求数量，即新请求加上所有早于或等于 3000 毫秒前的请求。
保证 每次对 ping 的调用都使用比之前更大的 t 值。

## 示例
### 示例 1
输入：
["RecentCounter", "ping", "ping", "ping", "ping"]
[[], [1], [100], [3001], [3002]]
输出：
[null, 1, 2, 3, 3]

## 解题思路
用一个slice记录Ping的时间t，因为t是递增的，先追加到尾部，
再从头部查找大于等于t-3000的值，截断前面小于t-3000的

## 解法1
```go
package p0933

type RecentCounter struct {
  data []int
}

func Constructor() RecentCounter {
  data := make([]int, 0, 100)
  return RecentCounter{data: data}
}

func (this *RecentCounter) Ping(t int) int {
  this.data = append(this.data, t)
  n := len(this.data)
  i := 0
  for ; i < n; i++ {
    if this.data[i] >= t-3000 {
      break
    }
  }
  this.data = this.data[i:]
  return len(this.data)
}
```
