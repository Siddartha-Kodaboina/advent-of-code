// Package helpers provides common utility functions for Advent of Code puzzles.
package helpers

// Point represents a 2D coordinate.
type Point struct {
	X, Y int
}

// Point3D represents a 3D coordinate.
type Point3D struct {
	X, Y, Z int
}

// Directions4 contains the four cardinal directions (N, S, E, W).
var Directions4 = []Point{
	{0, -1}, // Up (North)
	{0, 1},  // Down (South)
	{1, 0},  // Right (East)
	{-1, 0}, // Left (West)
}

// Directions8 contains all eight directions (including diagonals).
var Directions8 = []Point{
	{0, -1},  // Up
	{0, 1},   // Down
	{1, 0},   // Right
	{-1, 0},  // Left
	{1, -1},  // Up-Right
	{-1, -1}, // Up-Left
	{1, 1},   // Down-Right
	{-1, 1},  // Down-Left
}

// Manhattan returns the Manhattan distance between two points.
func Manhattan(x1, y1, x2, y2 int) int {
	return Abs(x2-x1) + Abs(y2-y1)
}

// ManhattanP returns the Manhattan distance between two Points.
func ManhattanP(a, b Point) int {
	return Abs(b.X-a.X) + Abs(b.Y-a.Y)
}

// InBounds checks if coordinates are within bounds.
func InBounds(x, y, width, height int) bool {
	return x >= 0 && x < width && y >= 0 && y < height
}

// Abs returns the absolute value of an integer.
func Abs(n int) int {
	if n < 0 {
		return -n
	}
	return n
}

// Min returns the minimum of two integers.
func Min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

// Max returns the maximum of two integers.
func Max(a, b int) int {
	if a > b {
		return a
	}
	return b
}

// MinSlice returns the minimum value in a slice.
func MinSlice(nums []int) int {
	if len(nums) == 0 {
		panic("MinSlice: empty slice")
	}
	min := nums[0]
	for _, n := range nums[1:] {
		if n < min {
			min = n
		}
	}
	return min
}

// MaxSlice returns the maximum value in a slice.
func MaxSlice(nums []int) int {
	if len(nums) == 0 {
		panic("MaxSlice: empty slice")
	}
	max := nums[0]
	for _, n := range nums[1:] {
		if n > max {
			max = n
		}
	}
	return max
}

// Sum returns the sum of all integers in a slice.
func Sum(nums []int) int {
	total := 0
	for _, n := range nums {
		total += n
	}
	return total
}

// Product returns the product of all integers in a slice.
func Product(nums []int) int {
	if len(nums) == 0 {
		return 0
	}
	total := 1
	for _, n := range nums {
		total *= n
	}
	return total
}

// Range generates a slice of integers from start to end (exclusive).
func Range(start, end int) []int {
	if end <= start {
		return []int{}
	}
	result := make([]int, end-start)
	for i := range result {
		result[i] = start + i
	}
	return result
}

// RangeInc generates a slice of integers from start to end (inclusive).
func RangeInc(start, end int) []int {
	return Range(start, end+1)
}

// Reverse reverses a slice in place and returns it.
func Reverse[T any](slice []T) []T {
	for i, j := 0, len(slice)-1; i < j; i, j = i+1, j-1 {
		slice[i], slice[j] = slice[j], slice[i]
	}
	return slice
}

// ReverseCopy returns a reversed copy of a slice.
func ReverseCopy[T any](slice []T) []T {
	result := make([]T, len(slice))
	for i, v := range slice {
		result[len(slice)-1-i] = v
	}
	return result
}

// Contains checks if a slice contains a value.
func Contains[T comparable](slice []T, val T) bool {
	for _, v := range slice {
		if v == val {
			return true
		}
	}
	return false
}

// IndexOf returns the index of val in slice, or -1 if not found.
func IndexOf[T comparable](slice []T, val T) int {
	for i, v := range slice {
		if v == val {
			return i
		}
	}
	return -1
}

// Map applies a function to each element of a slice.
func Map[T, U any](slice []T, fn func(T) U) []U {
	result := make([]U, len(slice))
	for i, v := range slice {
		result[i] = fn(v)
	}
	return result
}

// Filter returns elements that satisfy the predicate.
func Filter[T any](slice []T, fn func(T) bool) []T {
	result := make([]T, 0)
	for _, v := range slice {
		if fn(v) {
			result = append(result, v)
		}
	}
	return result
}

// Reduce reduces a slice to a single value.
func Reduce[T, U any](slice []T, initial U, fn func(U, T) U) U {
	acc := initial
	for _, v := range slice {
		acc = fn(acc, v)
	}
	return acc
}

// Count counts elements satisfying the predicate.
func Count[T any](slice []T, fn func(T) bool) int {
	count := 0
	for _, v := range slice {
		if fn(v) {
			count++
		}
	}
	return count
}

// All returns true if all elements satisfy the predicate.
func All[T any](slice []T, fn func(T) bool) bool {
	for _, v := range slice {
		if !fn(v) {
			return false
		}
	}
	return true
}

// Any returns true if any element satisfies the predicate.
func Any[T any](slice []T, fn func(T) bool) bool {
	for _, v := range slice {
		if fn(v) {
			return true
		}
	}
	return false
}

// Unique returns a slice with duplicates removed (preserves order).
func Unique[T comparable](slice []T) []T {
	seen := make(map[T]bool)
	result := make([]T, 0)
	for _, v := range slice {
		if !seen[v] {
			seen[v] = true
			result = append(result, v)
		}
	}
	return result
}

// Chunk splits a slice into chunks of the given size.
func Chunk[T any](slice []T, size int) [][]T {
	if size <= 0 {
		panic("Chunk: size must be positive")
	}
	var chunks [][]T
	for i := 0; i < len(slice); i += size {
		end := i + size
		if end > len(slice) {
			end = len(slice)
		}
		chunks = append(chunks, slice[i:end])
	}
	return chunks
}

// Zip combines two slices into pairs.
func Zip[T, U any](a []T, b []U) [][2]any {
	length := len(a)
	if len(b) < length {
		length = len(b)
	}
	result := make([][2]any, length)
	for i := 0; i < length; i++ {
		result[i] = [2]any{a[i], b[i]}
	}
	return result
}

// Keys returns the keys of a map.
func Keys[K comparable, V any](m map[K]V) []K {
	keys := make([]K, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	return keys
}

// Values returns the values of a map.
func Values[K comparable, V any](m map[K]V) []V {
	vals := make([]V, 0, len(m))
	for _, v := range m {
		vals = append(vals, v)
	}
	return vals
}
