package p0264

import (
	"container/heap"
)

type Solution1 struct{}

func (s *Solution1) nthUglyNumber(n int) int {
	factors := []int{2, 3, 5}
	h := &minHeap{}
	heap.Init(h)
	heap.Push(h, 1)

	x := 0
	for i := 1; i <= n; i++ {
		x = heap.Pop(h).(int)
		for _, f := range factors {
			heap.Push(h, x*f)
		}
		for (*h)[0] == x {
			heap.Pop(h)
		}
	}
	return x
}

type minHeap []int

func (h minHeap) Len() int {
	return len(h)
}

func (h minHeap) Less(i, j int) bool {
	return h[i] < h[j]
}

func (h minHeap) Swap(i, j int) {
	h[i], h[j] = h[j], h[i]
}

func (h *minHeap) Push(x any) {
	*h = append(*h, x.(int))
}

func (h *minHeap) Pop() any {
	old := *h
	n := len(old)
	ret := old[n-1]
	*h = old[:n-1]
	return ret
}
