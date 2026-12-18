package p2352

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestEqualPairs_1(t *testing.T) {
	for _, s := range solutions() {
		grid := [][]int{{3, 2, 1}, {1, 7, 6}, {2, 7, 7}}
		assert.Equal(t, 1, s.equalPairs(grid))

		grid = [][]int{{3, 1, 2, 2}, {1, 4, 4, 5}, {2, 4, 2, 2}, {2, 4, 2, 2}}
		assert.Equal(t, 3, s.equalPairs(grid))
	}
}

func TestEqualPairs_2(t *testing.T) {
	for _, s := range solutions() {
		grid := [][]int{{1, 2, 3}}
		assert.Equal(t, 0, s.equalPairs(grid))

		grid = [][]int{}
		assert.Equal(t, 0, s.equalPairs(grid))

		grid = [][]int{{1, 2, 3}, {4, 5, 6}, {7, 8, 9}}
		assert.Equal(t, 0, s.equalPairs(grid))
	}
}

func solutions() []equalRowAndColumn {
	return []equalRowAndColumn{
		&Solution1{}, &Solution2{},
		&Solution4{}, &Solution4g{}, &Solution4g2{},
	}
}
