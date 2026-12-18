package common

type MinRootHeap []int

func (h MinRootHeap) Len() int {
	return len(h)
}

func (h MinRootHeap) Less(i, j int) bool {
	return h[i] < h[j]
}

func (h MinRootHeap) Swap(i, j int) {
	h[i], h[j] = h[j], h[i]
}

func (h *MinRootHeap) Push(x any) {
	*h = append(*h, x.(int))
}
func (h *MinRootHeap) Pop() any {
	if h.Len() <= 0 {
		return nil
	}
	top := h.Len() - 1
	ret := (*h)[top]
	*h = (*h)[:top]
	return ret
}
func (h *MinRootHeap) Peek() any {
	if h.Len() <= 0 {
		return nil
	}
	return (*h)[h.Len()-1]
}
