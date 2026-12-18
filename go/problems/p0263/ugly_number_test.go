package p0263

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestUglyNumber_1(t *testing.T) {
	for _, s := range build() {
		n := -2
		assert.False(t, s.isUgly(n), n)

		n = 0
		assert.False(t, s.isUgly(n), n)

		n = 7
		assert.False(t, s.isUgly(n), n)

		n = 111
		assert.False(t, s.isUgly(n), n)
	}
}

func TestUglyNumber_2(t *testing.T) {
	for _, s := range build() {
		for n := 2; n < 1000; n *= 2 {
			assert.True(t, s.isUgly(n), n)
		}
		for n := 3; n < 1000; n *= 3 {
			assert.True(t, s.isUgly(n), n)
		}

		for n := 5; n < 1000; n *= 5 {
			assert.True(t, s.isUgly(n), n)
		}
	}
}

func build() []uglyNumber {
	return []uglyNumber{
		&Solution1{}, &Solution2{},
	}
}
