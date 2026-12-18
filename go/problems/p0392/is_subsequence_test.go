package p0392

import (
	"testing"

	"leetcode/golang/problems/common"
)

func TestIsSubsequence_1(t *testing.T) {
	for _, so := range solutions() {
		ss := "abc"
		tt := "abcd"
		b := so.isSubsequence(ss, tt)
		common.AssertTrue(t, so, b)

		ss = ""
		tt = "abc"
		b = so.isSubsequence(ss, tt)
		common.AssertTrue(t, so, b)

		ss = "abcd"
		tt = "abcd"
		b = so.isSubsequence(ss, tt)
		common.AssertTrue(t, so, b)
	}
}

func TestIsSubsequence_2(t *testing.T) {
	for _, so := range solutions() {
		ss := "abx"
		tt := "abcd"
		b := so.isSubsequence(ss, tt)
		common.AssertFalse(t, so, b)

		ss = "abcd"
		tt = "abc"
		b = so.isSubsequence(ss, tt)
		common.AssertFalse(t, so, b)
	}
}

func solutions() []isSubsequence {
	return []isSubsequence{
		&Solution1{}, &Solution2{},
	}
}
