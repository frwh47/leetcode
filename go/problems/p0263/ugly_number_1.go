package p0263

type Solution1 struct{}

func (s *Solution1) isUgly(n int) bool {
	if n <= 0 {
		return false
	}
	factors := []int{2, 3, 5}
	for _, f := range factors {
		for n%f == 0 {
			n = n / f
		}
	}
	return n == 1
}
