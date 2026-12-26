package p0841

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func solutions() []keysAndRooms {
	return []keysAndRooms{
		&Solution1{}, &Solution1g{}, &Solution2{}, &Solution1F{},
	}
}

func TestCanVisitAllRooms_1(t *testing.T) {
	for _, so := range solutions() {
		rooms := [][]int{{1}, {2}, {3}, {}}
		assert.True(t, so.canVisitAllRooms(rooms))

		rooms = [][]int{}
		assert.True(t, so.canVisitAllRooms(rooms))

		rooms = [][]int{{1}}
		assert.True(t, so.canVisitAllRooms(rooms))

		rooms = [][]int{{0, 1, 2, 3}, {0, 1, 2}, {0, 1}, {}}
		assert.True(t, so.canVisitAllRooms(rooms))

		rooms = [][]int{{0, 1}, {0, 1, 2}, {0, 1, 2, 3}, {}}
		assert.True(t, so.canVisitAllRooms(rooms))
	}
}

func TestCanVisitAllRooms_2(t *testing.T) {
	for _, so := range solutions() {
		rooms := [][]int{{1, 3}, {3, 0, 1}, {2}, {0}}
		assert.False(t, so.canVisitAllRooms(rooms))

		rooms = [][]int{{0}, {}}
		assert.False(t, so.canVisitAllRooms(rooms))

		rooms = [][]int{{1}, {1, 0}, {2}}
		assert.False(t, so.canVisitAllRooms(rooms))
	}
}
