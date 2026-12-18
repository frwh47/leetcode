package p0724

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestPivotIndex_1(t *testing.T) {
	for _, s := range solutions() {
		nums := []int{1, 7, 3, 6, 5, 6}
		assert.Equal(t, 3, s.pivotIndex(nums))

		nums = []int{1, 2, -2}
		assert.Equal(t, 0, s.pivotIndex(nums))

		nums = []int{-2, 2, 7}
		assert.Equal(t, 2, s.pivotIndex(nums))

		nums = []int{1, 2, 3}
		assert.Equal(t, -1, s.pivotIndex(nums))
	}
}

func solutions() []pivotIndex {
	return []pivotIndex{
		&Solution0{}, &Solution1{},
	}
}
