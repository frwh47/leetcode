package p0373

import "container/heap"

type Solution1 struct {
}

/*
len(nums1) = N1
len(nums2) = N2

k + k*log(k) = O(k)
*/
func (s *Solution1) kSmallestPairs(nums1 []int, nums2 []int, k int) [][]int {
	if len(nums1) == 0 || len(nums2) == 0 || k < 1 {
		return nil
	}

	h := &minHeap{}
	heap.Init(h)

	for i, max := 0, len(nums1); i < k && i < max; i++ {
		sum := nums1[i] + nums2[0]
		heap.Push(h, &heapItem{i: i, j: 0, sum: sum})
	}

	ret := [][]int{}
	for h.Len() > 0 && len(ret) < k {
		ht := heap.Pop(h).(*heapItem)
		ret = append(ret, []int{nums1[ht.i], nums2[ht.j]})
		if ht.j+1 < len(nums2) {
			sum := nums1[ht.i] + nums2[ht.j+1]
			heap.Push(h, &heapItem{i: ht.i, j: ht.j + 1, sum: sum})
		}
	}

	return ret
}

type heapItem struct {
	i, j, sum int
}

type minHeap []*heapItem

func (h minHeap) Len() int {
	return len(h)
}

func (h minHeap) Less(i, j int) bool {
	return h[i].sum < h[j].sum
}

func (h minHeap) Swap(i, j int) {
	h[i], h[j] = h[j], h[i]
}

func (h *minHeap) Push(x any) {
	*h = append(*h, x.(*heapItem))
}
func (h *minHeap) Pop() any {
	n := h.Len()
	old := *h
	ret := old[n-1]
	*h = old[:n-1]
	return ret
}
