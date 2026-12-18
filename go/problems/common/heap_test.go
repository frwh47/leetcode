package common

import (
	"container/heap"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestHeap_1(t *testing.T) {
	h := &MinRootHeap{}
	heap.Init(h)

	n := 500
	for i := 1; i <= n; i++ {
		heap.Push(h, i)
		assert.Equal(t, 1, (*h)[0])
		assert.Equal(t, i, h.Len())
	}
	for i := 1; i <= n; i++ {
		val := heap.Pop(h)
		assert.Equal(t, i, val)
		assert.Equal(t, n-i, h.Len())
	}
}

func TestHeap_2(t *testing.T) {
	h := &MinRootHeap{}
	heap.Init(h)

	n := 500
	for i := n; i >= 1; i-- {
		heap.Push(h, i)
		assert.Equal(t, i, (*h)[0])
		assert.Equal(t, n-i+1, h.Len())
	}
	for i := 1; i <= n; i++ {
		val := heap.Pop(h)
		assert.Equal(t, i, val)
		assert.Equal(t, n-i, h.Len())
	}
}
