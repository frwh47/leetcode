package p1466

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func solutions() []reorderRoutes {
	return []reorderRoutes{
		&Solution6{},
		&Solution1{},
	}
}

func TestMinReorder_1(t *testing.T) {
	for _, so := range solutions() {
		n := 6
		connections := [][]int{{0, 1}, {1, 3}, {2, 3}, {4, 0}, {4, 5}}
		assert.Equal(t, 3, so.minReorder(n, connections))

		n = 5
		connections = [][]int{{1, 0}, {1, 2}, {3, 2}, {3, 4}}
		assert.Equal(t, 2, so.minReorder(n, connections))

		n = 3
		connections = [][]int{{1, 0}, {2, 0}}
		assert.Equal(t, 0, so.minReorder(n, connections))

		n = 6
		connections = [][]int{{4, 5}, {0, 1}, {1, 3}, {2, 3}, {4, 0}}
		assert.Equal(t, 3, so.minReorder(n, connections))
	}
}

func TestMinReorder_bigData(t *testing.T) {
	these := []reorderRoutes{&Solution1{}}
	for _, so := range these {
		n := 3
		connections := [][]int{{0, 1}, {1, 2}}
		assert.Equal(t, 2, so.minReorder(n, connections))

		n = 50000 // len(big_connections)+1
		connections = big_connections
		assert.Equal(t, 25066, so.minReorder(n, connections))
	}
}
