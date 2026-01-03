// Package runner provides utilities for running Advent of Code solutions.
package runner

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"aoc/pkg/aocapi"
	"aoc/pkg/utils"
)

// Solution represents a day's solution functions.
type Solution struct {
	Part1 func(input string) any
	Part2 func(input string) any
}

// RunResult contains the result of running a solution.
type RunResult struct {
	Part    int
	Answer  any
	Time    time.Duration
	Success bool
	Error   error
}

// Run executes a solution and returns the results.
func Run(sol Solution, input string, part int) []RunResult {
	var results []RunResult

	if part == 0 || part == 1 {
		if sol.Part1 != nil {
			result := runPart(1, sol.Part1, input)
			results = append(results, result)
		}
	}

	if part == 0 || part == 2 {
		if sol.Part2 != nil {
			result := runPart(2, sol.Part2, input)
			results = append(results, result)
		}
	}

	return results
}

func runPart(part int, fn func(string) any, input string) RunResult {
	timer := utils.StartTimer()

	defer func() {
		if r := recover(); r != nil {
			// Panic recovery will be handled by returning error
		}
	}()

	var answer any
	var err error

	func() {
		defer func() {
			if r := recover(); r != nil {
				err = fmt.Errorf("panic: %v", r)
			}
		}()
		answer = fn(input)
	}()

	elapsed := timer.ElapsedDuration()

	if err != nil {
		return RunResult{Part: part, Error: err, Time: elapsed}
	}

	return RunResult{
		Part:    part,
		Answer:  answer,
		Time:    elapsed,
		Success: true,
	}
}

// PrintResults prints the results in a nice format.
func PrintResults(results []RunResult) {
	for _, r := range results {
		if r.Error != nil {
			fmt.Printf("Part %d: ERROR - %v\n", r.Part, r.Error)
		} else {
			fmt.Printf("Part %d: %v (%s)\n", r.Part, r.Answer, formatDuration(r.Time))
		}
	}
}

func formatDuration(d time.Duration) string {
	if d < time.Microsecond {
		return fmt.Sprintf("%dns", d.Nanoseconds())
	}
	if d < time.Millisecond {
		return fmt.Sprintf("%.2fµs", float64(d.Nanoseconds())/1000)
	}
	if d < time.Second {
		return fmt.Sprintf("%.2fms", float64(d.Nanoseconds())/1000000)
	}
	return fmt.Sprintf("%.2fs", d.Seconds())
}

// GetInput reads the input file for a given year and day.
func GetInput(year, day int) (string, error) {
	// First try the standard location
	path := fmt.Sprintf("%d/day%02d/input.txt", year, day)
	if data, err := os.ReadFile(path); err == nil {
		return strings.TrimRight(string(data), "\n"), nil
	}

	// Try without leading zero
	path = fmt.Sprintf("%d/day%d/input.txt", year, day)
	if data, err := os.ReadFile(path); err == nil {
		return strings.TrimRight(string(data), "\n"), nil
	}

	return "", fmt.Errorf("input file not found for %d day %d", year, day)
}

// GetExample reads the example file for a given year and day.
func GetExample(year, day int) (string, error) {
	// Try standard locations
	paths := []string{
		fmt.Sprintf("%d/day%02d/example.txt", year, day),
		fmt.Sprintf("%d/day%d/example.txt", year, day),
	}

	for _, path := range paths {
		if data, err := os.ReadFile(path); err == nil {
			return strings.TrimRight(string(data), "\n"), nil
		}
	}

	return "", fmt.Errorf("example file not found for %d day %d", year, day)
}

// FetchInput downloads and saves the input for a year/day.
func FetchInput(year, day int) error {
	path := fmt.Sprintf("%d/day%02d/input.txt", year, day)

	// Create directory if needed
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}

	return aocapi.FetchAndSave(year, day, path)
}

// SubmitAnswer submits an answer for a year/day/part.
func SubmitAnswer(year, day, part int, answer any) error {
	answerStr := aocapi.FormatAnswer(answer)

	fmt.Printf("Submitting answer for %d Day %d Part %d: %s\n", year, day, part, answerStr)

	result, err := aocapi.SubmitAnswer(year, day, part, answerStr)
	if err != nil {
		return err
	}

	if result.Success {
		fmt.Printf("✓ %s\n", result.Message)
	} else if result.TooSoon {
		fmt.Printf("⏳ %s\n", result.Message)
	} else {
		fmt.Printf("✗ %s\n", result.Message)
	}

	return nil
}

// SaveLastAnswer saves the answer for later submission.
func SaveLastAnswer(year, day, part int, answer any) error {
	path := fmt.Sprintf("%d/day%02d/.last_answer_%d", year, day, part)

	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}

	return os.WriteFile(path, []byte(aocapi.FormatAnswer(answer)), 0644)
}

// LoadLastAnswer loads the last saved answer.
func LoadLastAnswer(year, day, part int) (string, error) {
	path := fmt.Sprintf("%d/day%02d/.last_answer_%d", year, day, part)
	data, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	return string(data), nil
}
