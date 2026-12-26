package p1926

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func solutions() []nearestExit {
	return []nearestExit{
		&Solution1{},
		&Solution2{},
	}
}

func TestNearestExit(t *testing.T) {
	for _, so := range solutions() {
		maze := [][]byte{{'+', '+', '.', '+'}, {'.', '.', '.', '+'}, {'+', '+', '+', '.'}}
		entrance := []int{1, 2}
		assert.Equal(t, 1, so.nearestExit(maze, entrance))

		maze = [][]byte{{'+', '+', '+'}, {'.', '.', '.'}, {'+', '+', '+'}}
		entrance = []int{1, 0}
		assert.Equal(t, 2, so.nearestExit(maze, entrance))

		maze = [][]byte{{'.', '+'}}
		entrance = []int{0, 0}
		assert.Equal(t, -1, so.nearestExit(maze, entrance))
	}
}
