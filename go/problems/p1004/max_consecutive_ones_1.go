package p1004

type Solution1 struct{}

func (so *Solution1) longestOnes(nums []int, k int) int {
	longest := 0
	left, count0 := 0, 0
	for right, n := range nums {
		count0 += 1 - n
		for count0 > k {
			count0 -= 1 - nums[left]
			left++
		}
		longest = max(longest, right-left+1)
	}

	return longest
}
