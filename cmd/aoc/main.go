// Command aoc is the CLI for running Advent of Code solutions.
package main

import (
	"flag"
	"fmt"
	"os"
	"time"

	"aoc/pkg/aocapi"
	"aoc/pkg/runner"
)

func main() {
	// Define flags
	yearFlag := flag.Int("year", time.Now().Year(), "Year of the puzzle")
	dayFlag := flag.Int("day", 0, "Day of the puzzle (1-25)")
	partFlag := flag.Int("part", 0, "Part to run (1 or 2, 0 for both)")
	fetchFlag := flag.Bool("fetch", false, "Fetch input from AOC")
	submitFlag := flag.Bool("submit", false, "Submit the answer")
	exampleFlag := flag.Bool("example", false, "Use example input instead of real input")

	flag.Parse()

	// Validate flags
	if *dayFlag < 1 || *dayFlag > 25 {
		fmt.Println("Error: day must be between 1 and 25")
		flag.Usage()
		os.Exit(1)
	}

	// Handle fetch command
	if *fetchFlag {
		fmt.Printf("Fetching input for %d Day %d...\n", *yearFlag, *dayFlag)
		if err := runner.FetchInput(*yearFlag, *dayFlag); err != nil {
			fmt.Printf("Error: %v\n", err)
			os.Exit(1)
		}
		fmt.Println("Input saved!")
		return
	}

	// Handle submit command
	if *submitFlag {
		if *partFlag < 1 || *partFlag > 2 {
			fmt.Println("Error: part must be 1 or 2 for submission")
			os.Exit(1)
		}

		answer, err := runner.LoadLastAnswer(*yearFlag, *dayFlag, *partFlag)
		if err != nil {
			fmt.Printf("Error: No saved answer found. Run the solution first.\n")
			os.Exit(1)
		}

		if err := runner.SubmitAnswer(*yearFlag, *dayFlag, *partFlag, answer); err != nil {
			fmt.Printf("Error: %v\n", err)
			os.Exit(1)
		}
		return
	}

	// Run solution
	var input string
	var err error

	if *exampleFlag {
		input, err = runner.GetExample(*yearFlag, *dayFlag)
		if err != nil {
			fmt.Printf("Error reading example: %v\n", err)
			os.Exit(1)
		}
		fmt.Printf("=== %d Day %d (Example) ===\n", *yearFlag, *dayFlag)
	} else {
		input, err = runner.GetInput(*yearFlag, *dayFlag)
		if err != nil {
			// Try to fetch if not found
			fmt.Printf("Input not found, attempting to fetch...\n")
			if fetchErr := runner.FetchInput(*yearFlag, *dayFlag); fetchErr != nil {
				fmt.Printf("Error: %v\n", fetchErr)
				os.Exit(1)
			}
			input, err = runner.GetInput(*yearFlag, *dayFlag)
			if err != nil {
				fmt.Printf("Error: %v\n", err)
				os.Exit(1)
			}
		}
		fmt.Printf("=== %d Day %d ===\n", *yearFlag, *dayFlag)
	}

	// Note: In actual use, solutions would be registered and looked up
	// For now, this is a placeholder that shows how the CLI would work
	fmt.Println("Note: Solution registration not implemented in main CLI.")
	fmt.Println("Use 'go test' or run the day's solution directly.")
	fmt.Printf("Input length: %d characters\n", len(input))
	_ = aocapi.FormatAnswer // silence unused import
}
