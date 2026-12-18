package p0238

type Solution3 struct{}

/**
 * 双重循环
 * 时间复杂度 O(N^2)
 * 空间复杂度 O(1)
 */
func (s *Solution3) productExceptSelf(nums []int) []int {
	length := len(nums)
	answer := make([]int, length)

	for i := range nums {
		product := 1
		for j, n := range nums {
			if i != j {
				product *= n
			}
		}
		answer[i] = product
	}
	return answer
}
