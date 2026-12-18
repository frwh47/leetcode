package common

import "container/heap"

type MaxRootHeap []int

func (h MaxRootHeap) Len() int {
	return len(h)
}
func (h MaxRootHeap) Less(i, j int) bool {
	return h[i] > h[j]
}
func (h MaxRootHeap) Swap(i, j int) {
	h[i], h[j] = h[j], h[i]
}

func (h *MaxRootHeap) Push(x any) {
	*h = append(*h, x.(int))
}

func (h *MaxRootHeap) Pop() any {
	n := h.Len()
	old := *h
	ret := old[n-1]
	*h = old[:n-1]
	return ret
}

func (h *MaxRootHeap) Remove(x any) {
	cache := make([]int, 0)

	for h.Len() > 0 {
		y := heap.Pop(h).(int)
		if y == x {
			break
		} else {
			cache = append(cache, y)
		}
	}

	for _, y := range cache {
		heap.Push(h, y)
	}
}
