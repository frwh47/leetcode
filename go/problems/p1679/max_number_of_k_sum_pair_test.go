package p1679

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestMaxOperations_1(t *testing.T) {
	for _, s := range solutions() {
		nums := []int{1, 2, 3, 4}
		k := 5
		expected := 2
		actual := s.maxOperations(nums, k)
		assert.Equal(t, expected, actual)

		nums = []int{1, 2, 3, 4, 5, 1, 2, 3, 4}
		k = 5
		expected = 4
		actual = s.maxOperations(nums, k)
		assert.Equal(t, expected, actual)

		nums = []int{1, 2, 3, 4, 5, -1, -2, 1, 2, 6, 7}
		k = 5
		expected = 4
		actual = s.maxOperations(nums, k)
		assert.Equal(t, expected, actual)
	}
}

func TestMaxOperations_2(t *testing.T) {
	for _, s := range solutions() {
		nums := []int{1, 2, 3, 4}
		k := 8
		expected := 0
		actual := s.maxOperations(nums, k)
		assert.Equal(t, expected, actual)

		nums = []int{1, 2, 3, 4, 5, 1, 2, 3, 4}
		k = 10
		expected = 0
		actual = s.maxOperations(nums, k)
		assert.Equal(t, expected, actual)
	}
}

func solutions() []maxNumberOfKSumPair {
	return []maxNumberOfKSumPair{
		&Solution1{}, &Solution2{},
	}
}

func TestMap_1(t *testing.T) {
	m := make(map[int]int)
	assert.Equal(t, 0, m[1])
	m[1] = 1
	assert.Equal(t, 1, m[1])

	assert.Equal(t, 0, m[2])
	m[2]++
	assert.Equal(t, 1, m[2])
}
