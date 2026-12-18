package p0347

import (
	"container/heap"
)

func (s *Solution1) topKFrequent(nums []int, k int) []int {
	m := make(map[int]int)
	for _, num := range nums {
		m[num]++
	}
	//fmt.Println("m = ", m)

	h := &NumberFrequentHeap{}
	heap.Init(h)
	for num, freq := range m {
		if h.Len() < k || (*h)[0].freq < freq {
			heap.Push(h, NumberFrequent{num: num, freq: freq})
			if h.Len() > k {
				heap.Pop(h)
			}
		}
	}
	//fmt.Println("h = ", h)

	topK := make([]int, 0, k)
	for h.Len() > 0 {
		num := heap.Pop(h).(NumberFrequent).num
		topK = append(topK, num)
	}
	//fmt.Println("topK = ", topK)

	return topK
}

type Solution1 struct {
}

type NumberFrequent struct {
	num  int
	freq int
}

type NumberFrequentHeap []NumberFrequent

func (h NumberFrequentHeap) Len() int {
	return len(h)
}
func (h NumberFrequentHeap) Less(i, j int) bool {
	return h[i].freq < h[j].freq
}
func (h NumberFrequentHeap) Swap(i, j int) {
	h[i], h[j] = h[j], h[i]
}

func (h *NumberFrequentHeap) Push(x interface{}) {
	*h = append(*h, x.(NumberFrequent))
}

func (h *NumberFrequentHeap) Pop() interface{} {
	old := *h
	n := h.Len()
	ret := old[n-1]
	*h = old[0 : n-1]
	return ret
}
