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
