// 1929. Concatenation of Array

package L1929

func getConcatenation(nums []int) []int {
	n := len(nums)
	ans := make([]int, 2*n)
	copy(ans, nums)
	copy(ans[n:], nums)
	return ans
}
