// Package ds provides data structures for Advent of Code puzzles.
package ds

// Set is a generic set implementation.
type Set[T comparable] map[T]struct{}

// NewSet creates a new empty set.
func NewSet[T comparable]() Set[T] {
	return make(Set[T])
}

// NewSetFrom creates a set from a slice.
func NewSetFrom[T comparable](items []T) Set[T] {
	s := make(Set[T], len(items))
	for _, item := range items {
		s[item] = struct{}{}
	}
	return s
}

// Add adds an item to the set.
func (s Set[T]) Add(item T) {
	s[item] = struct{}{}
}

// AddAll adds multiple items to the set.
func (s Set[T]) AddAll(items ...T) {
	for _, item := range items {
		s[item] = struct{}{}
	}
}

// Remove removes an item from the set.
func (s Set[T]) Remove(item T) {
	delete(s, item)
}

// Contains checks if an item is in the set.
func (s Set[T]) Contains(item T) bool {
	_, ok := s[item]
	return ok
}

// Len returns the number of items in the set.
func (s Set[T]) Len() int {
	return len(s)
}

// IsEmpty returns true if the set is empty.
func (s Set[T]) IsEmpty() bool {
	return len(s) == 0
}

// Clear removes all items from the set.
func (s Set[T]) Clear() {
	for k := range s {
		delete(s, k)
	}
}

// ToSlice returns the set as a slice (order not guaranteed).
func (s Set[T]) ToSlice() []T {
	result := make([]T, 0, len(s))
	for item := range s {
		result = append(result, item)
	}
	return result
}

// Clone returns a copy of the set.
func (s Set[T]) Clone() Set[T] {
	result := make(Set[T], len(s))
	for item := range s {
		result[item] = struct{}{}
	}
	return result
}

// Union returns a new set with items from both sets.
func (s Set[T]) Union(other Set[T]) Set[T] {
	result := s.Clone()
	for item := range other {
		result[item] = struct{}{}
	}
	return result
}

// Intersect returns a new set with items in both sets.
func (s Set[T]) Intersect(other Set[T]) Set[T] {
	result := NewSet[T]()
	for item := range s {
		if other.Contains(item) {
			result[item] = struct{}{}
		}
	}
	return result
}

// Difference returns a new set with items in s but not in other.
func (s Set[T]) Difference(other Set[T]) Set[T] {
	result := NewSet[T]()
	for item := range s {
		if !other.Contains(item) {
			result[item] = struct{}{}
		}
	}
	return result
}

// SymmetricDifference returns items in either set but not both.
func (s Set[T]) SymmetricDifference(other Set[T]) Set[T] {
	result := NewSet[T]()
	for item := range s {
		if !other.Contains(item) {
			result[item] = struct{}{}
		}
	}
	for item := range other {
		if !s.Contains(item) {
			result[item] = struct{}{}
		}
	}
	return result
}

// IsSubset returns true if all items in s are in other.
func (s Set[T]) IsSubset(other Set[T]) bool {
	for item := range s {
		if !other.Contains(item) {
			return false
		}
	}
	return true
}

// IsSuperset returns true if all items in other are in s.
func (s Set[T]) IsSuperset(other Set[T]) bool {
	return other.IsSubset(s)
}

// Equal returns true if both sets contain the same items.
func (s Set[T]) Equal(other Set[T]) bool {
	if len(s) != len(other) {
		return false
	}
	return s.IsSubset(other)
}

// Pop removes and returns an arbitrary item from the set.
func (s Set[T]) Pop() (T, bool) {
	for item := range s {
		delete(s, item)
		return item, true
	}
	var zero T
	return zero, false
}
