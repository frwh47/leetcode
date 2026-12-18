package p0264

import "math"

type Solution3 struct{}

func (s *Solution3) nthUglyNumber(n int) int {
	if n <= 0 {
		return 0
	}
	factors := [3]int{2, 3, 5}
	p := [3]int{1, 1, 1}
	candidates := [3]int{0, 0, 0}
	dp := make([]int, n+1)
	dp[1] = 1

	for i := 2; i <= n; i++ {
		min := math.MaxInt
		for j := 0; j < len(candidates); j++ {
			candidates[j] = factors[j] * dp[p[j]]
			if candidates[j] < min {
				min = candidates[j]
			}
		}

		for j := 0; j < len(p); j++ {
			if candidates[j] == min {
				p[j]++
			}
		}
		dp[i] = min
	}
	return dp[n]
}
