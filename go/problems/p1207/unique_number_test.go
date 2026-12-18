package problems

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestUniqueNumber_1(t *testing.T) {
	for _, s := range solutions() {
		nums := []int{1, 2, 2, 1, 1, 3}
		assert.True(t, s.uniqueOccurrences(nums))

		nums = []int{-3, 0, 1, -3, 1, 1, 1, -3, 10, 0}
		assert.True(t, s.uniqueOccurrences(nums))

		nums = []int{1, 2}
		assert.False(t, s.uniqueOccurrences(nums))
	}
}

func solutions() []uniqueNumber {
	return []uniqueNumber{
		&Solution1{},
	}
}
