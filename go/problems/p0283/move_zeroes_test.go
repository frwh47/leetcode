package p0283

import (
	"slices"
	"testing"
)

func AssertSliceEqual[S ~[]E, E comparable](t *testing.T, obj any, expected, actual S) {
	if !slices.Equal(expected, actual) {
		t.Errorf("%s %T not equal\n expected: %v\n   actual: %v\n", t.Name(), obj, expected, actual)
	}
}

func TestMoveZeroes_1(t *testing.T) {
	for _, s := range solutions() {
		nums := []int{1, 0, 2, 0, 3, 4, 0, 5}
		expected := []int{1, 2, 3, 4, 5, 0, 0, 0}
		s.moveZeroes(nums)
		AssertSliceEqual(t, s, expected, nums)

		nums = []int{0, 0, 3, 4, 5, 0}
		expected = []int{3, 4, 5, 0, 0, 0}
		s.moveZeroes(nums)
		AssertSliceEqual(t, s, expected, nums)
	}
}

func TestMoveZeroes_2(t *testing.T) {
	for _, s := range solutions() {
		nums := []int{1, 2, 3, 4, 5}
		expected := []int{1, 2, 3, 4, 5}
		s.moveZeroes(nums)
		AssertSliceEqual(t, s, expected, nums)

		nums = []int{0, 0, 0}
		expected = []int{0, 0, 0}
		s.moveZeroes(nums)
		AssertSliceEqual(t, s, expected, nums)

		nums = []int{}
		expected = []int{}
		s.moveZeroes(nums)
		AssertSliceEqual(t, s, expected, nums)

		nums = nil
		expected = nil
		s.moveZeroes(nums)
		AssertSliceEqual(t, s, expected, nums)
	}
}

func solutions() []moveZeroes {
	return []moveZeroes{
		&Solution1{}, &Solution2{},
	}
}
