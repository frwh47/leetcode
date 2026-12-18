package p1201

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestNthUglyNumber_1(t *testing.T) {
	for _, s := range build() {
		a, b, c := 2, 3, 5
		n := 0
		for i := 1; i <= 20_000; i++ {
			if i%a == 0 || i%b == 0 || i%c == 0 {
				n++
				assert.Equal(t, i, s.nthUglyNumber(n, a, b, c))
			}
		}
	}
}

func build() []uglyNumberIII {
	return []uglyNumberIII{
		&Solution1{}, &Solution2{},
	}
}
