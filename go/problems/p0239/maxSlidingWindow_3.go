package p0239

type Solution3 struct {
}

func (s *Solution3) maxSlidingWindow(nums []int, k int) []int {
	length := len(nums)
	if length == 0 || k < 1 || length < k {
		return []int{}
	}

	ret := make([]int, 0, length-k+1)
	for i := 0; i+k <= length; i++ {
		max := nums[i]
		for j := i; j < i+k; j++ {
			if nums[j] > max {
				max = nums[j]
			}
		}
		ret = append(ret, max)
	}
	return ret
}
