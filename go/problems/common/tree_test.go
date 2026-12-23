package common

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestBuildTree(t *testing.T) {
	nums := []any{1, 2, 3, 4, 5, 6}
	root := BuildTree(nums)
	assert.True(t, root != nil)
	assert.EqualValues(t, nums, TreeToSlice(root))

	nums = []any{1, 2, 3, nil, 5, 6, nil, 10, 11, nil, 13}
	root = BuildTree(nums)
	assert.True(t, root != nil)
	assert.EqualValues(t, nums, TreeToSlice(root))
}
