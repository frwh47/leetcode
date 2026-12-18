package common

import (
	"fmt"
	"math"
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"
)

func AssertTrue(t *testing.T, obj any, b bool) {
	if !b {
		t.Errorf("%s %T not true\n actual: %v\n", t.Name(), obj, b)
	}
}

func AssertFalse(t *testing.T, obj any, b bool) {
	if b {
		t.Errorf("%s %T not false\n actual: %v\n", t.Name(), obj, b)
	}
}

func AssertEquals(t *testing.T, obj any, expected, actual float64) {
	if math.Abs(expected-actual) > 1e-6 {
		t.Errorf("%s %T not equal\n expected: %v\n   actual: %v\n", t.Name(), obj, expected, actual)
	}
}

func AssertSliceEqual[S ~[]E, E comparable](t *testing.T, obj any, expected, actual S) {
	if !slices.Equal(expected, actual) {
		t.Errorf("%s %T not equal\n expected: %v\n   actual: %v\n", t.Name(), obj, expected, actual)
	}
}

func AssertArrayEqual(t *testing.T, expected []int, actual []int) {
	msg := fmt.Sprintf("\nexpected: %v\n  actual: %v", expected, actual)
	ok := assert.Equal(t, len(expected), len(actual), msg)

	for i := 0; ok && i < len(expected); i++ {
		ok = assert.Equal(t, expected[i], actual[i], msg)
	}
}

func Assert2DArrayEqual(t *testing.T, expected [][]int, actual [][]int) {
	msg := fmt.Sprintf("\nexpected: %v\n  actual: %v", expected, actual)
	ok := assert.Equal(t, len(expected), len(actual), msg)

	for i := 0; ok && i < len(expected); i++ {
		ok = assert.Equal(t, len(expected[i]), len(actual[i]), msg)
	}

	for i := 0; ok && i < len(expected); i++ {
		for j := 0; ok && j < len(expected[0]); j++ {
			ok = assert.Equal(t, expected[i][j], actual[i][j], msg)
		}
	}
}
