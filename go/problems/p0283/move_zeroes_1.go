package p0283

// 为了方便单元测试，给每一种解法增加一个struct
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
