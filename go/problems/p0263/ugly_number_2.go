package p0263

type Solution2 struct{}

func (s *Solution2) isUgly(n int) bool {
	if n <= 0 {
		return false
	}
	factors := []int{3, 5}
	for _, f := range factors {
		for n%f == 0 {
			n = n / f
		}
	}
	return n&(n-1) == 0
}
