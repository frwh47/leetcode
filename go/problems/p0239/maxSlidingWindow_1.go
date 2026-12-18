package p0239

type Solution1 struct {
}

func (s *Solution1) maxSlidingWindow(nums []int, k int) []int {
	length := len(nums)
	if length == 0 || k < 1 || length < k {
		return []int{}
	}

	ret := make([]int, 0, length-k+1)
	deque := make([]int, 0, k)

	for i, num := range nums {
		if len(deque) > 0 && deque[0] <= i-k {
			deque = deque[1:]
		}

		for len(deque) > 0 && nums[deque[len(deque)-1]] < num {
			deque = deque[:len(deque)-1]
		}
		deque = append(deque, i)

		if i >= k-1 {
			ret = append(ret, nums[deque[0]])
		}
	}
	return ret
}
