package p1201

import "math"

type Solution2 struct{}

func (s *Solution2) nthUglyNumber(n, a, b, c int) int {
	if n < 1 || a < 1 || b < 1 || c < 1 {
		return 0
	}
	// 暴力枚举，n很大会很慢
	for i, k := 1, 0; i < math.MaxInt; i++ {
		if i%a == 0 || i%b == 0 || i%c == 0 {
			k++
			if k == n {
				return i
			}
		}
	}
	return 0
}
