package p0450

import (
	"fmt"
	"testing"

	"leetcode/golang/problems/common"

	"github.com/stretchr/testify/assert"
)

func solutions() []deleteNodeInBST {
	return []deleteNodeInBST{
		&Solution1{}, &Solution2{}, &Solution3{}, &Solution4{},
	}
}

func TestDeleteNode_1(t *testing.T) {
	for _, so := range solutions() {
		data := []any{5, 3, 6, 2, 4, nil, 7}
		root := common.BuildTree(data)
		assert.EqualValues(t, data, common.TreeToSlice(root))

		expected := []any{5, 4, 6, 2, nil, nil, 7}
		root = so.deleteNode(root, 3)
		assert.EqualValues(t, expected, common.TreeToSlice(root))

		root = so.deleteNode(root, 0)
		assert.EqualValues(t, expected, common.TreeToSlice(root))

		root = so.deleteNode(root, 5)
		expected = []any{6, 4, 7, 2}
		assert.EqualValues(t, expected, common.TreeToSlice(root))

		root = so.deleteNode(root, 2)
		expected = []any{6, 4, 7}
		assert.EqualValues(t, expected, common.TreeToSlice(root))

		root = so.deleteNode(root, 6)
		expected = []any{7, 4}
		assert.EqualValues(t, expected, common.TreeToSlice(root))
	}
}

func TestDeleteNode_2(t *testing.T) {
	for _, so := range solutions() {
		data := []any{50, 30, 70, nil, 40, 60}
		root := common.BuildTree(data)
		assert.EqualValues(t, data, common.TreeToSlice(root))
		root = so.deleteNode(root, 30)
		expected := []any{50, 40, 70, nil, nil, 60}
		assert.EqualValues(t, expected, common.TreeToSlice(root))

		root = so.deleteNode(root, 70)
		expected = []any{50, 40, 60}
		assert.EqualValues(t, expected, common.TreeToSlice(root))

		data = []any{50, 30, 70, nil, 40, 60, nil, 35, 45}
		root = common.BuildTree(data)
		assert.EqualValues(t, data, common.TreeToSlice(root))
		root = so.deleteNode(root, 30)
		expected = []any{50, 40, 70, 35, 45, 60}
		msg := fmt.Sprintf("%T", so)
		assert.EqualValues(t, expected, common.TreeToSlice(root), msg)

		data = []any{50, 30, 70, nil, 40, 60, nil, 35, 45, nil, 65}
		root = common.BuildTree(data)
		assert.EqualValues(t, data, common.TreeToSlice(root))
		root = so.deleteNode(root, 70)
		expected = []any{50, 30, 60, nil, 40, nil, 65, 35, 45}
		msg = fmt.Sprintf("%T", so)
		assert.EqualValues(t, expected, common.TreeToSlice(root), msg)
	}
}

func TestDeleteNode_3(t *testing.T) {
	for _, so := range solutions() {
		data := []any{}
		root := common.BuildTree(data)
		assert.EqualValues(t, data, common.TreeToSlice(root))
		root = so.deleteNode(root, 50)
		expected := []any{}
		assert.EqualValues(t, expected, common.TreeToSlice(root))

		data = []any{50}
		root = common.BuildTree(data)
		assert.EqualValues(t, data, common.TreeToSlice(root))
		root = so.deleteNode(root, 50)
		expected = []any{}
		assert.EqualValues(t, expected, common.TreeToSlice(root))

		data = []any{50, 20, 70, 10, 30, 60, 90}
		root = common.BuildTree(data)
		assert.EqualValues(t, data, common.TreeToSlice(root))
		root = so.deleteNode(root, 50)
		expected = []any{60, 20, 70, 10, 30, nil, 90}
		assert.EqualValues(t, expected, common.TreeToSlice(root))
	}
}
