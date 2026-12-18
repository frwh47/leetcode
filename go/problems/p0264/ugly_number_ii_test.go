package p0264

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestNthUglyNumber_1(t *testing.T) {
	for _, s := range build() {
		uglyNumbers := []int{1, 2, 3, 4, 5, 6, 8, 9, 10, 12, 15, 16, 18, 20, 24, 25, 27, 30, 32, 36, 40, 45, 48, 50}
		for n := 1; n <= len(uglyNumbers); n++ {
			un := s.nthUglyNumber(n)
			assert.Equal(t, uglyNumbers[n-1], un)
		}
	}
}

func TestNthUglyNumber_2(t *testing.T) {
	for _, s := range build() {
		n := 1
		un := s.nthUglyNumber(n)
		assert.Equal(t, 1, un)

		n = 10
		un = s.nthUglyNumber(n)
		assert.Equal(t, 12, un)

		n = 100
		un = s.nthUglyNumber(n)
		assert.Equal(t, 1536, un)

		n = 1000
		un = s.nthUglyNumber(n)
		assert.Equal(t, 51200000, un)
	}
}

func build() []uglyNumberII {
	return []uglyNumberII{
		&Solution1{}, &Solution2{}, &Solution3{},
	}
}
