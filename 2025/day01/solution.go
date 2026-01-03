// Advent of Code 2025 - Day 1: Secret Entrance
package main

import (
	"flag"
	"fmt"
	"os"

	"aoc/pkg/aoc/parse"
	"aoc/pkg/utils"
)

func main() {
	partFlag := flag.Int("part", 0, "Part to run (1 or 2, 0 for both)")
	exampleFlag := flag.Bool("example", false, "Use example.txt instead of input.txt")
	flag.Parse()

	// Read input
	inputFile := "input.txt"
	if *exampleFlag {
		inputFile = "example.txt"
	}

	input := utils.ReadFile(inputFile)

	// Run parts
	if *partFlag == 0 || *partFlag == 1 {
		timer := utils.StartTimer()
		result := Part1(input)
		fmt.Printf("Part 1: %v (%s)\n", result, timer.Elapsed())
		saveAnswer(1, result)
	}

	if *partFlag == 0 || *partFlag == 2 {
		timer := utils.StartTimer()
		result := Part2(input)
		fmt.Printf("Part 2: %v (%s)\n", result, timer.Elapsed())
		saveAnswer(2, result)
	}
}

func saveAnswer(part int, answer any) {
	f, err := os.Create(fmt.Sprintf(".last_answer_%d", part))
	if err == nil {
		fmt.Fprintf(f, "%v", answer)
		f.Close()
	}
}

// Part1 solves part 1 of the puzzle.
// Count how many times the dial points at 0 after any rotation.
func Part1(input string) any {
	lines := parse.Lines(input)
	utils.Debug("Input has %d instructions", len(lines))

	position := 50 // Dial starts at 50
	count := 0     // Count times we land on 0

	for _, line := range lines {
		if len(line) < 2 {
			continue
		}

		direction := line[0]            // 'L' or 'R'
		distance := parse.Int(line[1:]) // The number after L/R

		if direction == 'R' {
			position = (position + distance) % 100
		} else { // 'L'
			position = (position - distance%100 + 100) % 100
		}

		utils.Debug("After %s: position = %d", line, position)

		if position == 0 {
			count++
		}
	}

	return count
}

// Part2 solves part 2 of the puzzle.
// TODO: Update after seeing Part 2 requirements
func Part2(input string) any {
	lines := parse.Lines(input)
	utils.Debug("Input has %d lines", len(lines))

	// Part 2 will be revealed after solving Part 1
	position := 50 // Dial starts at 50
	count := 0     // Count times we land on 0

	for _, line := range lines {
		if len(line) < 2 {
			continue
		}

		direction := line[0]            // 'L' or 'R'
		distance := parse.Int(line[1:]) // The number after L/R

		if direction == 'R' {
			// dtoHundered := 100 - position
			tripsThoughZero := (distance) / 100
			if position+(distance%100) >= 100 {
				tripsThoughZero++
			}
			// + (100-(position)%100)/dtoHundered
			count = count + tripsThoughZero
			oldPosition := position
			position = (position + distance) % 100
			fmt.Println("line: ", line, "OldPosition: ", oldPosition, "tripsThoughZero: ", tripsThoughZero, "count: ", count, "NewPosition", position)

		} else { // 'L'
			dtoZero := position
			if position == 0 {
				dtoZero = 100
			}
			tripsThoughZero := (distance) / 100
			if distance%100 >= dtoZero {
				tripsThoughZero++
			}
			// + ((distance)%100)/dtoZero
			count = count + tripsThoughZero
			oldPosition := position
			position = (position - distance%100 + 100) % 100
			fmt.Println("line: ", line, "OldPosition: ", oldPosition, "tripsThoughZero: ", tripsThoughZero, "count: ", count, "NewPosition", position)

		}

		utils.Debug("After %s: position = %d", line, position)

		// if position == 0 {
		// 	count++
		// }
	}

	return count
}
