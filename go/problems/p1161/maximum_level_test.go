package p1161

import (
	"testing"

	"leetcode/golang/problems/common"

	"github.com/stretchr/testify/assert"
)

func TestMaxLevelSum_1(t *testing.T) {
	for _, so := range solutions() {
		data := []any{}
		root := common.BuildTree(data)
		assert.Equal(t, 0, so.maxLevelSum(root))

		data = []any{1}
		root = common.BuildTree(data)
		assert.Equal(t, 1, so.maxLevelSum(root))

		data = []any{1, 2, 3, 4, 5}
		root = common.BuildTree(data)
		assert.Equal(t, 3, so.maxLevelSum(root))

		data = []any{1, 4, 5, 2, 7}
		root = common.BuildTree(data)
		assert.Equal(t, 2, so.maxLevelSum(root))
	}
}

func solutions() []maximumLevel {
	return []maximumLevel{
		&Solution1{}, &Solution2{},
	}
}
