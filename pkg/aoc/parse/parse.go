// Package parse provides utilities for parsing Advent of Code puzzle inputs.
package parse

import (
	"regexp"
	"strconv"
	"strings"
)

// Lines splits input into lines, trimming whitespace and removing empty lines at the end.
func Lines(input string) []string {
	input = strings.TrimSpace(input)
	if input == "" {
		return []string{}
	}
	return strings.Split(input, "\n")
}

// LinesRaw splits input into lines without trimming (preserves empty lines).
func LinesRaw(input string) []string {
	return strings.Split(input, "\n")
}

// Blocks splits input by double newlines (blank line separators).
func Blocks(input string) []string {
	input = strings.TrimSpace(input)
	if input == "" {
		return []string{}
	}
	return strings.Split(input, "\n\n")
}

// Ints extracts all integers (including negative) from a string.
// Example: "abc123def-456ghi78" → [123, -456, 78]
func Ints(s string) []int {
	re := regexp.MustCompile(`-?\d+`)
	matches := re.FindAllString(s, -1)
	result := make([]int, 0, len(matches))
	for _, m := range matches {
		n, _ := strconv.Atoi(m)
		result = append(result, n)
	}
	return result
}

// Int parses a single integer from a string, panics if invalid.
func Int(s string) int {
	s = strings.TrimSpace(s)
	n, err := strconv.Atoi(s)
	if err != nil {
		panic("parse.Int: invalid integer: " + s)
	}
	return n
}

// IntOr parses an integer, returning defaultVal if parsing fails.
func IntOr(s string, defaultVal int) int {
	s = strings.TrimSpace(s)
	n, err := strconv.Atoi(s)
	if err != nil {
		return defaultVal
	}
	return n
}

// Words splits a string by whitespace.
func Words(s string) []string {
	return strings.Fields(s)
}

// CSV splits a string by commas and trims whitespace from each element.
func CSV(s string) []string {
	parts := strings.Split(s, ",")
	result := make([]string, 0, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p != "" {
			result = append(result, p)
		}
	}
	return result
}

// Fields splits a string by a custom separator.
func Fields(s, sep string) []string {
	parts := strings.Split(s, sep)
	result := make([]string, 0, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		result = append(result, p)
	}
	return result
}

// Grid parses input into a 2D slice of runes.
func Grid(input string) [][]rune {
	lines := Lines(input)
	grid := make([][]rune, len(lines))
	for i, line := range lines {
		grid[i] = []rune(line)
	}
	return grid
}

// GridBytes parses input into a 2D slice of bytes.
func GridBytes(input string) [][]byte {
	lines := Lines(input)
	grid := make([][]byte, len(lines))
	for i, line := range lines {
		grid[i] = []byte(line)
	}
	return grid
}

// GridInt parses a grid of single digits into a 2D slice of ints.
// Example: "123\n456" → [[1,2,3], [4,5,6]]
func GridInt(input string) [][]int {
	lines := Lines(input)
	grid := make([][]int, len(lines))
	for i, line := range lines {
		grid[i] = make([]int, len(line))
		for j, ch := range line {
			grid[i][j] = int(ch - '0')
		}
	}
	return grid
}

// Chars splits a string into individual characters.
func Chars(s string) []string {
	result := make([]string, len(s))
	for i, ch := range s {
		result[i] = string(ch)
	}
	return result
}

// MustInt converts string to int, panics on error.
func MustInt(s string) int {
	return Int(s)
}

// MustInts converts slice of strings to ints, panics on error.
func MustInts(strs []string) []int {
	result := make([]int, len(strs))
	for i, s := range strs {
		result[i] = Int(s)
	}
	return result
}
