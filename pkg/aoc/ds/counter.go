package ds

import "sort"

// Counter counts occurrences of items.
type Counter[T comparable] map[T]int

// NewCounter creates a new empty counter.
func NewCounter[T comparable]() Counter[T] {
	return make(Counter[T])
}

// NewCounterFrom creates a counter from a slice.
func NewCounterFrom[T comparable](items []T) Counter[T] {
	c := make(Counter[T])
	for _, item := range items {
		c[item]++
	}
	return c
}

// Add increments the count of an item.
func (c Counter[T]) Add(item T) {
	c[item]++
}

// AddN increments the count by n.
func (c Counter[T]) AddN(item T, n int) {
	c[item] += n
}

// Get returns the count of an item.
func (c Counter[T]) Get(item T) int {
	return c[item]
}

// Set sets the count of an item.
func (c Counter[T]) Set(item T, count int) {
	if count <= 0 {
		delete(c, item)
	} else {
		c[item] = count
	}
}

// Remove removes an item from the counter.
func (c Counter[T]) Remove(item T) {
	delete(c, item)
}

// Contains checks if an item has count > 0.
func (c Counter[T]) Contains(item T) bool {
	return c[item] > 0
}

// Total returns the sum of all counts.
func (c Counter[T]) Total() int {
	total := 0
	for _, count := range c {
		total += count
	}
	return total
}

// Len returns the number of unique items.
func (c Counter[T]) Len() int {
	return len(c)
}

// Items returns all items (order not guaranteed).
func (c Counter[T]) Items() []T {
	result := make([]T, 0, len(c))
	for item := range c {
		result = append(result, item)
	}
	return result
}

// CountItem represents an item with its count.
type CountItem[T comparable] struct {
	Item  T
	Count int
}

// MostCommon returns the n most common items.
func (c Counter[T]) MostCommon(n int) []CountItem[T] {
	items := make([]CountItem[T], 0, len(c))
	for item, count := range c {
		items = append(items, CountItem[T]{Item: item, Count: count})
	}
	sort.Slice(items, func(i, j int) bool {
		return items[i].Count > items[j].Count
	})
	if n > len(items) {
		n = len(items)
	}
	return items[:n]
}

// LeastCommon returns the n least common items.
func (c Counter[T]) LeastCommon(n int) []CountItem[T] {
	items := make([]CountItem[T], 0, len(c))
	for item, count := range c {
		items = append(items, CountItem[T]{Item: item, Count: count})
	}
	sort.Slice(items, func(i, j int) bool {
		return items[i].Count < items[j].Count
	})
	if n > len(items) {
		n = len(items)
	}
	return items[:n]
}

// Max returns the item with the highest count.
func (c Counter[T]) Max() (T, int) {
	var maxItem T
	maxCount := 0
	first := true
	for item, count := range c {
		if first || count > maxCount {
			maxItem = item
			maxCount = count
			first = false
		}
	}
	return maxItem, maxCount
}

// Min returns the item with the lowest count.
func (c Counter[T]) Min() (T, int) {
	var minItem T
	minCount := 0
	first := true
	for item, count := range c {
		if first || count < minCount {
			minItem = item
			minCount = count
			first = false
		}
	}
	return minItem, minCount
}

// Clone returns a copy of the counter.
func (c Counter[T]) Clone() Counter[T] {
	result := make(Counter[T], len(c))
	for item, count := range c {
		result[item] = count
	}
	return result
}

// Merge adds counts from another counter.
func (c Counter[T]) Merge(other Counter[T]) {
	for item, count := range other {
		c[item] += count
	}
}

// Subtract subtracts counts from another counter.
func (c Counter[T]) Subtract(other Counter[T]) {
	for item, count := range other {
		c[item] -= count
		if c[item] <= 0 {
			delete(c, item)
		}
	}
}
