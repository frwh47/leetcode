package p0547

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func solutions() []numberOfProvinces {
	return []numberOfProvinces{
		&Solution1{}, &Solution2{},
	}
}

func Test_1(t *testing.T) {
	for _, so := range solutions() {
		isConnected := [][]int{{1, 1, 0}, {1, 1, 0}, {0, 0, 1}}
		assert.Equal(t, 2, so.findCircleNum(isConnected))

		isConnected = [][]int{{1, 0, 0}, {0, 1, 0}, {0, 0, 1}}
		assert.Equal(t, 3, so.findCircleNum(isConnected))

		isConnected = [][]int{{1, 0, 1}, {0, 1, 1}, {1, 1, 1}}
		assert.Equal(t, 1, so.findCircleNum(isConnected))
	}
}
