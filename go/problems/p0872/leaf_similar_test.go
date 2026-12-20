package p0872

import (
	"testing"

	"leetcode/golang/problems/common"

	"github.com/stretchr/testify/assert"
)

func TestLeafSimilar_1(t *testing.T) {
	for _, so := range solutions() {
		nums1 := []int{}
		root1 := common.BuildTree(nums1)
		nums2 := []int{}
		root2 := common.BuildTree(nums2)
		assert.Equal(t, true, so.leafSimilar(root1, root2))

		nums1 = []int{1}
		root1 = common.BuildTree(nums1)
		nums2 = []int{1}
		root2 = common.BuildTree(nums2)
		assert.Equal(t, true, so.leafSimilar(root1, root2))

		nums1 = []int{1}
		root1 = common.BuildTree(nums1)
		nums2 = []int{2, 1}
		root2 = common.BuildTree(nums2)
		assert.Equal(t, true, so.leafSimilar(root1, root2))

		nums1 = []int{1, 2}
		root1 = common.BuildTree(nums1)
		nums2 = []int{1, 2}
		root2 = common.BuildTree(nums2)
		assert.Equal(t, true, so.leafSimilar(root1, root2))

		nums1 = []int{1, 2, 3}
		root1 = common.BuildTree(nums1)
		nums2 = []int{1, 2, 3}
		root2 = common.BuildTree(nums2)
		assert.Equal(t, true, so.leafSimilar(root1, root2))

		nums1 = []int{1, 2, 3, 4}
		root1 = common.BuildTree(nums1)
		nums2 = []int{1, 2, 3, 4}
		root2 = common.BuildTree(nums2)
		assert.Equal(t, true, so.leafSimilar(root1, root2))

		nums1 = []int{1, 2, 3, 4}
		root1 = common.BuildTree(nums1)
		nums2 = []int{1, 4, 3}
		root2 = common.BuildTree(nums2)
		assert.Equal(t, true, so.leafSimilar(root1, root2))
	}
}

func TestLeafSimilar_2(t *testing.T) {
	for _, so := range solutions() {
		nums1 := []int{1}
		root1 := common.BuildTree(nums1)
		nums2 := []int{}
		root2 := common.BuildTree(nums2)
		assert.Equal(t, false, so.leafSimilar(root1, root2))

		nums1 = []int{1, 2}
		root1 = common.BuildTree(nums1)
		nums2 = []int{2, 1}
		root2 = common.BuildTree(nums2)
		assert.Equal(t, false, so.leafSimilar(root1, root2))
	}
}

func solutions() []leafSimilar {
	return []leafSimilar{
		&Solution0{}, &Solution1{}, &Solution6{},
	}
}
