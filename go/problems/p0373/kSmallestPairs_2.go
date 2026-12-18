package p0373

import (
	"container/heap"
)

type Solution2 struct {
}

func (s *Solution2) kSmallestPairs(nums1 []int, nums2 []int, k int) [][]int {
	if len(nums1) == 0 || len(nums2) == 0 || k < 1 {
		return nil
	}
	h := &maxHeap{}
	heap.Init(h)

	for i, n1 := range nums1 {
		if i >= k {
			break
		}
		for j, n2 := range nums2 {
			if j >= k {
				break
			}
			//fmt.Println("n1 = ", n1, " n2 = ", n2)
			if h.Len() < k {
				heap.Push(h, newHeapItem2(n1, n2))
			} else if n1+n2 < (*h)[0].sum {
				heap.Pop(h)
				heap.Push(h, newHeapItem2(n1, n2))
			} else {
				break
			}
		}
	}

	ret := make([][]int, h.Len())
	//fmt.Println("heap = ", h)
	for i := h.Len() - 1; i >= 0; i-- {
		p := heap.Pop(h).(*heapItem2)
		ret[i] = []int{p.n1, p.n2}
	}
	return ret
}

type heapItem2 struct {
	n1, n2, sum int
}

func newHeapItem2(n1, n2 int) *heapItem2 {
	return &heapItem2{n1, n2, n1 + n2}
}

type maxHeap []*heapItem2

func (h maxHeap) Len() int {
	return len(h)
}

func (h maxHeap) Less(i, j int) bool {
	pi, pj := h[i], h[j]
	return pi.sum > pj.sum
}

func (h maxHeap) Swap(i, j int) {
	h[i], h[j] = h[j], h[i]
}

func (h *maxHeap) Push(x any) {
	*h = append(*h, x.(*heapItem2))
}
func (h *maxHeap) Pop() any {
	old := *h
	n := h.Len()
	ret := old[n-1]
	*h = old[:n-1]
	return ret
}
