package L1929

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGetConcatenation(t *testing.T) {
	// 测试用例 1：正常情况
	nums := []int{1, 2, 1}
	expected := []int{1, 2, 1, 1, 2, 1}
	actual := getConcatenation(nums)

	require.Equal(t, expected, actual)
	assert.Equal(t, expected, actual)
}
