package p1431

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestKidsWithCandies(t *testing.T) {
	for _, s := range solutions() {
		candies := []int{2, 3, 5, 1, 3}
		extraCandies := 3
		expected := []bool{true, true, true, false, true}

		actual := s.kidsWithCandies(candies, extraCandies)

		assert.Equal(t, expected, actual)
	}
}

func solutions() []findKidsWithTheGreatestNumberOfCandies {
	return []findKidsWithTheGreatestNumberOfCandies{
		&Solution1{},
	}
}
