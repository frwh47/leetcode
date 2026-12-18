package p0513

import (
	"leetcode/golang/problems/common"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestFindBottomLeftValue_1(t *testing.T) {
	data := []int{0}
	root := common.BuildTree(data)
	expected := 0
	for _, s := range build() {
		actual := s.findBottomLeftValue(root)
		assert.Equal(t, expected, actual)
	}
}

func TestFindBottomLeftValue_2(t *testing.T) {
	data := []int{0, 1, 2, 3, 4, 5}
	root := common.BuildTree(data)
	expected := 3
	for _, s := range build() {
		actual := s.findBottomLeftValue(root)
		assert.Equal(t, expected, actual)
	}
}

func build() []findBottomLeftValue {
	return []findBottomLeftValue{
		&Solution1{}, &Solution2{}, &Solution3{},
	}
}
