package p0239

import (
	"container/heap"
)

type Solution2 struct{}

func (s *Solution2) maxSlidingWindow(nums []int, k int) []int {
	length := len(nums)
	if length == 0 || k < 1 || length < k {
		return []int{}
	}

	h := &MaxRootHeap{}
	heap.Init(h)

	ret := make([]int, 0, length-k+1)
	for i, num := range nums {
		heap.Push(h, heapItem{n: num, i: i})

		if i >= k-1 {
			for (*h)[0].i <= i-k {
				heap.Pop(h)
			}
			ret = append(ret, (*h)[0].n)
		}
	}

	return ret
}

type heapItem struct {
	n, i int
}
type MaxRootHeap []heapItem

func (h MaxRootHeap) Len() int {
	return len(h)
}
func (h MaxRootHeap) Less(i, j int) bool {
	return h[i].n > h[j].n
}
func (h MaxRootHeap) Swap(i, j int) {
	h[i], h[j] = h[j], h[i]
}

func (h *MaxRootHeap) Push(x any) {
	*h = append(*h, x.(heapItem))
}

func (h *MaxRootHeap) Pop() any {
	n := h.Len()
	old := *h
	ret := old[n-1]
	*h = old[:n-1]
	return ret
}
