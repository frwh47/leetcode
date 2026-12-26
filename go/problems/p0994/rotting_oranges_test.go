package p0994

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func solutions() []rottingOranges {
	return []rottingOranges{
		&Solution1{},
	}
}

func Test_1(t *testing.T) {
	for _, so := range solutions() {
		grid := [][]int{{2, 1, 1}, {1, 1, 0}, {0, 1, 1}}
		assert.Equal(t, 4, so.orangesRotting(grid))

		grid = [][]int{{2, 1, 1}, {0, 1, 1}, {1, 0, 1}}
		assert.Equal(t, -1, so.orangesRotting(grid))

		grid = [][]int{{0, 2}}
		assert.Equal(t, 0, so.orangesRotting(grid))
	}
}
