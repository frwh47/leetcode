package common

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestBuildTree(t *testing.T) {
	nums := []any{1, 2, 3, 4, 5, 6}
	root := BuildTree(nums)
	assert.True(t, root != nil)
}
