package p0347

import (
	"sort"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestTopK_1(t *testing.T) {
	nums := []int{1, 1, 1, 2, 2, 3}
	k := 2
	expected := []int{1, 2}
	test(t, nums, k, expected)
}

func TestTopK_2(t *testing.T) {
	nums := []int{1}
	k := 2
	expected := []int{1}
	test(t, nums, k, expected)
}

func TestTopK_3(t *testing.T) {
	nums := []int{1, 2, 3, 2, 1, 1, 2, 2, 2}
	k := 2
	expected := []int{1, 2}
	test(t, nums, k, expected)
}

func test(t *testing.T, nums []int, k int, expected []int) {
	for _, solution := range solutions() {
		actual := solution.topKFrequent(nums, k)
		sort.Ints(actual)

		assert.EqualValuesf(t, expected, actual, "%v != %v", expected, actual)
	}
}

func solutions() []TopKFrequent {
	return []TopKFrequent{
		&Solution1{},
		&Solution2{},
		&Solution3{},
	}
}
