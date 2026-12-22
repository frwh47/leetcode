package p0098

import (
	"testing"

	"leetcode/golang/problems/common"

	"github.com/stretchr/testify/assert"
)

func TestValidateBST_1(t *testing.T) {
	data := []any{10, 5, 15, 2, 8, 12, 18, 1, 3, 6, 9, 11, 13, 16, 19}
	root := common.BuildTree(data)
	expected := true
	for _, s := range build() {
		actual := s.isValidBST(root)
		assert.Equal(t, expected, actual)
	}
}

func TestValidateBST_2(t *testing.T) {
	data := []any{10, 5, 15}
	root := common.BuildTree(data)
	expected := true
	for _, s := range build() {
		actual := s.isValidBST(root)
		assert.Equal(t, expected, actual)
	}
}

func TestValidateBST_3(t *testing.T) {
	data := []any{10, 15}
	root := common.BuildTree(data)
	expected := false
	for _, s := range build() {
		actual := s.isValidBST(root)
		assert.Equal(t, expected, actual)
	}
}

func TestValidateBST_4(t *testing.T) {
	data := []any{10, 10, 10}
	root := common.BuildTree(data)
	expected := false
	for _, s := range build() {
		actual := s.isValidBST(root)
		assert.Equal(t, expected, actual)
	}
}

func build() []validateBST {
	return []validateBST{
		&Solution1{},
		&Solution2{},
	}
}
