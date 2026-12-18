package p1201

import "math"

type Solution1 struct{}

func (s *Solution1) nthUglyNumber(n, a, b, c int) int {
	if n < 1 || a < 1 || b < 1 || c < 1 {
		return 0
	}

	low, high := 0, math.MaxInt
	for low < high {
		mid := low + (high-low)/2
		k := countOfUglyNumber(mid, a, b, c)
		if k < n {
			low = mid + 1
		} else {
			high = mid
		}
	}
	return low
}

func countOfUglyNumber(n, a, b, c int) int {
	return n/a + n/b + n/c - n/lcm(a, b) - n/lcm(b, c) - n/lcm(c, a) + n/lcm(a, lcm(b, c))
}

// 最大公约数
func gcd(a, b int) int {
	a = abs(a)
	b = abs(b)

	for b != 0 {
		a, b = b, a%b
	}
	return a
}

// 最小公倍数
func lcm(a, b int) int {
	a = abs(a)
	b = abs(b)

	return a / gcd(a, b) * b
}

func abs(a int) int {
	if a < 0 {
		return -a
	}
	return a
}
