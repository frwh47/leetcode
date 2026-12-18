package p0264

import "container/heap"

type Solution2 struct{}

func (s *Solution2) nthUglyNumber(n int) int {
	factors := []int{2, 3, 5}

	h := &minHeap{}
	heap.Init(h)
	heap.Push(h, 1)
	seen := map[int]struct{}{1: {}}

	x := 0
	for i := 1; i <= n; i++ {
		x = heap.Pop(h).(int)

		for _, f := range factors {
			if _, has := seen[x*f]; !has {
				heap.Push(h, x*f)
				seen[x*f] = struct{}{}
			}
		}
	}
	return x
}
