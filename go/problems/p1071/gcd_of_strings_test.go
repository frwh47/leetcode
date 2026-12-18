package p1071

import (
	"slices"
	"sort"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestGcdOfStrings(t *testing.T) {
	for _, s := range solutions() {
		word1 := "ABCABCABC"
		word2 := "AX"
		expected := ""
		actual := s.gcdOfStrings(word1, word2)
		assert.Equal(t, expected, actual)

		word1 = "ABCABCABC"
		word2 = "ABCABC"
		expected = "ABC"
		actual = s.gcdOfStrings(word1, word2)
		assert.Equal(t, expected, actual)

		word1 = "AAAAA"
		word2 = "AA"
		expected = "A"
		actual = s.gcdOfStrings(word1, word2)
		assert.Equal(t, expected, actual)

		word1 = "AAAAAA"
		word2 = "AAA"
		expected = "AAA"
		actual = s.gcdOfStrings(word1, word2)
		assert.Equal(t, expected, actual)
	}
}

func TestFactors_1(t *testing.T) {
	factors := calcFactors(0)
	assert.EqualValues(t, []int{}, factors)

	factors = calcFactors(1)
	assert.EqualValues(t, []int{1}, factors)

	factors = calcFactors(81)
	assert.EqualValues(t, []int{1, 3, 9, 27, 81}, factors)

	factors = calcFactors(100)
	assert.EqualValues(t, []int{1, 2, 4, 5, 10, 20, 25, 50, 100}, factors)
}

func TestCommonFactors_1(t *testing.T) {
	factors := commonFactors(5, 7)
	assert.EqualValues(t, []int{1}, factors)

	factors = commonFactors(20, 100)
	assert.EqualValues(t, []int{1, 2, 4, 5, 10, 20}, factors)
}

func TestSort_1(t *testing.T) {
	data := []int{9, 7, 5, 3, 1, 2, 4, 6, 8}
	orderd := []int{1, 2, 3, 4, 5, 6, 7, 8, 9}
	reversed := []int{9, 8, 7, 6, 5, 4, 3, 2, 1}

	actual := slices.Clone(data)
	sort.Ints(actual)
	assert.Equal(t, orderd, actual)

	actual = slices.Clone(data)
	sort.Slice(actual, func(i, j int) bool {
		return actual[i] < actual[j]
	})
	assert.Equal(t, orderd, actual)

	actual = slices.Clone(data)
	slices.Sort(actual)
	assert.Equal(t, orderd, actual)

	actual = slices.Clone(data)
	sort.Sort(sort.Reverse(sort.IntSlice(actual)))
	assert.Equal(t, reversed, actual)
}

func solutions() []greatestCommonDivisorOfStrings {
	return []greatestCommonDivisorOfStrings{
		&Solution1{},
		&Solution2{},
	}
}
