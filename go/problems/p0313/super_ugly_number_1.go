package p0313

import (
	"math"
)

type Solution1 struct{}

func (s *Solution1) nthSuperUglyNumber(n int, primes []int) int {
	size := len(primes)
	if n < 1 || size == 0 {
		return 0
	}

	p := make([]int, size)
	for i := range p {
		p[i] = 1
	}
	numbers := make([]int, size)
	dp := make([]int, n+1)
	dp[1] = 1

	for k := 2; k <= n; k++ {
		min := math.MaxInt
		for i := 0; i < size; i++ {
			numbers[i] = primes[i] * dp[p[i]]
			if numbers[i] < min {
				min = numbers[i]
			}
		}
		for i := 0; i < size; i++ {
			if numbers[i] == min {
				p[i]++
			}
		}
		dp[k] = min
	}

	return dp[n]
}
