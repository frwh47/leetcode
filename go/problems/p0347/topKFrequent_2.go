package p0347

import "sort"

func (s *Solution2) topKFrequent(nums []int, k int) []int {
	m := make(map[int]int, 0)
	for _, num := range nums {
		m[num]++
	}

	arr := make([]int, len(m))
	for k, _ := range m {
		arr = append(arr, k)
	}

	sort.Slice(arr, func(i, j int) bool {
		return m[arr[i]] > m[arr[j]]
	})
	if len(m) < k {
		return arr[:len(m)]
	}
	return arr[:k]
}

type Solution2 struct {
}
