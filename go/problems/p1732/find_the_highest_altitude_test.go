package p1732

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestLargestAltitude_1(t *testing.T) {
	for _, s := range solutions() {
		gain := []int{-5, 1, 5, 0, -7}
		// The altitudes are [0,-5,-4,1,1,-6]. The highest is 1.
		assert.Equal(t, 1, s.largestAltitude(gain))

		gain = []int{-4, -3, -2, -1, 4, 3, 2}
		// The altitudes are [0,-4,-7,-9,-10,-6,-3,-1]. The highest is 0.
		assert.Equal(t, 0, s.largestAltitude(gain))
	}
}

func solutions() []findTheHighestAltitude {
	return []findTheHighestAltitude{
		&Solution1{},
	}
}
