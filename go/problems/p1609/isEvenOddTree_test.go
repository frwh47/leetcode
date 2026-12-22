package p1609

import (
	"leetcode/golang/problems/common"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestIsEvenOddTree(t *testing.T) {
	data := []any{}
	root := common.BuildTree(data)
	expected := false

	for _, s := range build() {
		actual := s.isEvenOddTree(root)
		assert.Equal(t, expected, actual)
	}
}

func TestIsEvenOddTree_2(t *testing.T) {
	data := []any{1, 10, 4, 3, 5, 7, 9, 12, 10, 8, 6, 4, 2}
	root := common.BuildTree(data)
	expected := true

	for _, s := range build() {
		actual := s.isEvenOddTree(root)
		assert.Equal(t, expected, actual)
	}
}

func build() []isEvenOddTree {

	return []isEvenOddTree{
		&Solution1{},
		&Solution2{},
	}
}
