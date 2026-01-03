package ds

// Deque is a double-ended queue implementation.
type Deque[T any] struct {
	items []T
	head  int
	tail  int
	len   int
}

// NewDeque creates a new empty deque.
func NewDeque[T any]() *Deque[T] {
	return &Deque[T]{
		items: make([]T, 8),
		head:  0,
		tail:  0,
		len:   0,
	}
}

// NewDequeFrom creates a deque from a slice.
func NewDequeFrom[T any](items []T) *Deque[T] {
	d := &Deque[T]{
		items: make([]T, max(len(items)*2, 8)),
		head:  0,
		tail:  len(items),
		len:   len(items),
	}
	copy(d.items, items)
	return d
}

func (d *Deque[T]) grow() {
	newItems := make([]T, len(d.items)*2)
	if d.head < d.tail {
		copy(newItems, d.items[d.head:d.tail])
	} else {
		n := copy(newItems, d.items[d.head:])
		copy(newItems[n:], d.items[:d.tail])
	}
	d.head = 0
	d.tail = d.len
	d.items = newItems
}

// PushFront adds an item to the front.
func (d *Deque[T]) PushFront(item T) {
	if d.len == len(d.items) {
		d.grow()
	}
	d.head = (d.head - 1 + len(d.items)) % len(d.items)
	d.items[d.head] = item
	d.len++
}

// PushBack adds an item to the back.
func (d *Deque[T]) PushBack(item T) {
	if d.len == len(d.items) {
		d.grow()
	}
	d.items[d.tail] = item
	d.tail = (d.tail + 1) % len(d.items)
	d.len++
}

// PopFront removes and returns the front item.
func (d *Deque[T]) PopFront() (T, bool) {
	if d.len == 0 {
		var zero T
		return zero, false
	}
	item := d.items[d.head]
	var zero T
	d.items[d.head] = zero // avoid memory leak
	d.head = (d.head + 1) % len(d.items)
	d.len--
	return item, true
}

// PopBack removes and returns the back item.
func (d *Deque[T]) PopBack() (T, bool) {
	if d.len == 0 {
		var zero T
		return zero, false
	}
	d.tail = (d.tail - 1 + len(d.items)) % len(d.items)
	item := d.items[d.tail]
	var zero T
	d.items[d.tail] = zero // avoid memory leak
	d.len--
	return item, true
}

// Front returns the front item without removing it.
func (d *Deque[T]) Front() (T, bool) {
	if d.len == 0 {
		var zero T
		return zero, false
	}
	return d.items[d.head], true
}

// Back returns the back item without removing it.
func (d *Deque[T]) Back() (T, bool) {
	if d.len == 0 {
		var zero T
		return zero, false
	}
	return d.items[(d.tail-1+len(d.items))%len(d.items)], true
}

// Len returns the number of items.
func (d *Deque[T]) Len() int {
	return d.len
}

// IsEmpty returns true if the deque is empty.
func (d *Deque[T]) IsEmpty() bool {
	return d.len == 0
}

// Clear removes all items.
func (d *Deque[T]) Clear() {
	d.items = make([]T, 8)
	d.head = 0
	d.tail = 0
	d.len = 0
}

// ToSlice returns the deque contents as a slice.
func (d *Deque[T]) ToSlice() []T {
	result := make([]T, d.len)
	for i := 0; i < d.len; i++ {
		result[i] = d.items[(d.head+i)%len(d.items)]
	}
	return result
}

// At returns the item at index i (0 = front).
func (d *Deque[T]) At(i int) (T, bool) {
	if i < 0 || i >= d.len {
		var zero T
		return zero, false
	}
	return d.items[(d.head+i)%len(d.items)], true
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}
