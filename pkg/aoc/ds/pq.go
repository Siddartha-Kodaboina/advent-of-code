package ds

import "container/heap"

// PQItem represents an item in the priority queue.
type PQItem[T any] struct {
	Value    T
	Priority int
	index    int
}

// pqHeap is the internal heap implementation.
type pqHeap[T any] []*PQItem[T]

func (h pqHeap[T]) Len() int           { return len(h) }
func (h pqHeap[T]) Less(i, j int) bool { return h[i].Priority < h[j].Priority }
func (h pqHeap[T]) Swap(i, j int) {
	h[i], h[j] = h[j], h[i]
	h[i].index = i
	h[j].index = j
}

func (h *pqHeap[T]) Push(x any) {
	n := len(*h)
	item := x.(*PQItem[T])
	item.index = n
	*h = append(*h, item)
}

func (h *pqHeap[T]) Pop() any {
	old := *h
	n := len(old)
	item := old[n-1]
	old[n-1] = nil
	item.index = -1
	*h = old[0 : n-1]
	return item
}

// PQ is a generic priority queue (min-heap by default).
type PQ[T any] struct {
	heap *pqHeap[T]
}

// NewPQ creates a new empty priority queue.
func NewPQ[T any]() *PQ[T] {
	h := make(pqHeap[T], 0)
	heap.Init(&h)
	return &PQ[T]{heap: &h}
}

// Push adds an item with the given priority.
func (pq *PQ[T]) Push(value T, priority int) {
	item := &PQItem[T]{
		Value:    value,
		Priority: priority,
	}
	heap.Push(pq.heap, item)
}

// Pop removes and returns the item with the lowest priority.
func (pq *PQ[T]) Pop() (T, int, bool) {
	if pq.Len() == 0 {
		var zero T
		return zero, 0, false
	}
	item := heap.Pop(pq.heap).(*PQItem[T])
	return item.Value, item.Priority, true
}

// Peek returns the item with the lowest priority without removing it.
func (pq *PQ[T]) Peek() (T, int, bool) {
	if pq.Len() == 0 {
		var zero T
		return zero, 0, false
	}
	item := (*pq.heap)[0]
	return item.Value, item.Priority, true
}

// Len returns the number of items in the queue.
func (pq *PQ[T]) Len() int {
	return pq.heap.Len()
}

// IsEmpty returns true if the queue is empty.
func (pq *PQ[T]) IsEmpty() bool {
	return pq.Len() == 0
}

// Clear removes all items from the queue.
func (pq *PQ[T]) Clear() {
	*pq.heap = (*pq.heap)[:0]
}

// MaxPQ is a max-heap priority queue.
type MaxPQ[T any] struct {
	pq *PQ[T]
}

// NewMaxPQ creates a new max-heap priority queue.
func NewMaxPQ[T any]() *MaxPQ[T] {
	return &MaxPQ[T]{pq: NewPQ[T]()}
}

// Push adds an item (higher priority = comes out first).
func (pq *MaxPQ[T]) Push(value T, priority int) {
	pq.pq.Push(value, -priority)
}

// Pop removes and returns the item with the highest priority.
func (pq *MaxPQ[T]) Pop() (T, int, bool) {
	val, pri, ok := pq.pq.Pop()
	return val, -pri, ok
}

// Peek returns the item with the highest priority without removing it.
func (pq *MaxPQ[T]) Peek() (T, int, bool) {
	val, pri, ok := pq.pq.Peek()
	return val, -pri, ok
}

// Len returns the number of items.
func (pq *MaxPQ[T]) Len() int {
	return pq.pq.Len()
}

// IsEmpty returns true if the queue is empty.
func (pq *MaxPQ[T]) IsEmpty() bool {
	return pq.pq.IsEmpty()
}
