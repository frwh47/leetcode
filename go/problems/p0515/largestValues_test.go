package p0515

import (
	"leetcode/golang/problems/common"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestLargestValues_1(t *testing.T) {
	data := []int{1, 2, 3, 4, 5, 6, 7, 8}
	root := common.BuildTree(data)
	expected := []int{1, 3, 7, 8}
	for _, s := range build() {
		actual := s.largestValues(root)
		assert.EqualValues(t, expected, actual)
	}
}

func TestLargestValues_2(t *testing.T) {
	data := []int{9, 8, 7, 6, 5, 4, 3, 2, 1}
	root := common.BuildTree(data)
	expected := []int{9, 8, 6, 2}
	for _, s := range build() {
		actual := s.largestValues(root)
		assert.EqualValues(t, expected, actual)
	}
}

func build() []largestValues {
	return []largestValues{
		&Solution1{},
	}
}
