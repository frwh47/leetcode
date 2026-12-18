package p0313

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestNthSuperUglyNumber_1(t *testing.T) {
	primes := []int{2, 3, 5}
	expected := []int{1, 2, 3, 4, 5, 6, 8, 9, 10, 12, 15, 16, 18, 20, 24, 25, 27, 30, 32, 36, 40, 45, 48, 50}
	for _, s := range build() {
		for i := 0; i < len(expected); i++ {
			actual := s.nthSuperUglyNumber(i+1, primes)
			assert.Equal(t, expected[i], actual)
		}
	}
}

func TestNthSuperUglyNumber_2(t *testing.T) {
	primes := []int{2, 3, 5}
	for _, s := range build() {
		n := 0
		for i := 1; i <= 1_000_000; i++ {
			if isUglyNumber(i, primes) {
				n++
				actual := s.nthSuperUglyNumber(n, primes)
				assert.Equal(t, i, actual)
			}
		}
	}
}

func isUglyNumber(number int, primes []int) bool {
	if number < 1 {
		return false
	}
	for _, f := range primes {
		for number%f == 0 {
			number /= f
		}
	}
	return number == 1
}

func build() []superUglyNumber {
	return []superUglyNumber{
		&Solution1{},
	}
}
