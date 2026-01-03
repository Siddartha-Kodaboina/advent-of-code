package main

import (
	"testing"

	"aoc/pkg/utils"
)

// Example input from the puzzle description
const exampleInput = `L68
L30
R48
L5
R60
L55
L1
L99
R14
L82`

// Expected answers for the example
const (
	examplePart1 = 3 // Dial lands on 0 three times
	examplePart2 = 6 // Dial lands on 0 three times
)

func TestPart1Example(t *testing.T) {
	got := Part1(exampleInput)
	if got != examplePart1 {
		t.Errorf("Part1(example) = %v, want %v", got, examplePart1)
	}
}

func TestPart2Example(t *testing.T) {
	got := Part2(exampleInput)
	if got != examplePart2 {
		t.Errorf("Part2(example) = %v, want %v", got, examplePart2)
	}
}

func TestPart1ExampleFile(t *testing.T) {
	if !utils.FileExists("example.txt") {
		t.Skip("example.txt not found")
	}

	input := utils.ReadFile("example.txt")
	got := Part1(input)

	want := examplePart1
	if got != want {
		t.Errorf("Part1(example.txt) = %v, want %v", got, want)
	}
}

// Test the dial movement logic
func TestDialMovement(t *testing.T) {
	// Starting at 50:
	// L68 -> 50 - 68 = -18 -> 82 (mod 100)
	// L30 -> 82 - 30 = 52
	// R48 -> 52 + 48 = 100 -> 0 (count!)
	// L5  -> 0 - 5 = -5 -> 95
	// R60 -> 95 + 60 = 155 -> 55
	// L55 -> 55 - 55 = 0 (count!)
	// L1  -> 0 - 1 = -1 -> 99
	// L99 -> 99 - 99 = 0 (count!)
	// R14 -> 0 + 14 = 14
	// L82 -> 14 - 82 = -68 -> 32

	// Total: 3 times landing on 0
	got := Part1(exampleInput)
	if got != 3 {
		t.Errorf("Expected 3 zero landings, got %v", got)
	}
}

// Benchmark tests
func BenchmarkPart1(b *testing.B) {
	if !utils.FileExists("input.txt") {
		b.Skip("input.txt not found")
	}
	input := utils.ReadFile("input.txt")
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		Part1(input)
	}
}

func BenchmarkPart2(b *testing.B) {
	if !utils.FileExists("input.txt") {
		b.Skip("input.txt not found")
	}
	input := utils.ReadFile("input.txt")
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		Part2(input)
	}
}
