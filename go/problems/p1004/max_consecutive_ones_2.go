package p1004

type Solution2 struct{}

func (s *Solution2) longestOnes(nums []int, k int) int {
	count, maxCount := 0, 0
	n := len(nums)
	k2 := k
	for i, j := 0, 0; i < n; i++ {
		if nums[i] == 1 {
			count++
		} else {
			if k2 > 0 {
				k2--
				count++
			} else {
				for j < i && nums[j] == 1 {
					count--
					j++
				}
				if j < i && nums[j] == 0 && k > 0 {
					count--
					j++
					k2++
				}
				if k2 > 0 {
					i--
				} else {
					count = 0
					k2 = k
					j = i
				}
			}
		}
		maxCount = max(maxCount, count)
	}
	return maxCount
}
