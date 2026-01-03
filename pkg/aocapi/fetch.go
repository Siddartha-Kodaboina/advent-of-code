// Package aocapi provides functions to interact with the Advent of Code website.
package aocapi

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/joho/godotenv"
)

const baseURL = "https://adventofcode.com"

// GetSession returns the AOC session cookie from environment.
func GetSession() (string, error) {
	// Try loading from .env file
	godotenv.Load()

	session := os.Getenv("AOC_SESSION")
	if session == "" {
		return "", fmt.Errorf("AOC_SESSION not set. Please set it in .env file or environment")
	}
	return session, nil
}

// FetchInput downloads the puzzle input for a given year and day.
func FetchInput(year, day int) (string, error) {
	session, err := GetSession()
	if err != nil {
		return "", err
	}

	url := fmt.Sprintf("%s/%d/day/%d/input", baseURL, year, day)

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return "", fmt.Errorf("failed to create request: %w", err)
	}

	req.AddCookie(&http.Cookie{
		Name:  "session",
		Value: session,
	})
	req.Header.Set("User-Agent", "github.com/your-username/advent-of-code (Go AOC CLI)")

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return "", fmt.Errorf("failed to fetch input: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return "", fmt.Errorf("failed to fetch input (status %d): %s", resp.StatusCode, string(body))
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("failed to read response: %w", err)
	}

	return strings.TrimRight(string(body), "\n"), nil
}

// FetchAndSave downloads the input and saves it to a file.
func FetchAndSave(year, day int, outputPath string) error {
	input, err := FetchInput(year, day)
	if err != nil {
		return err
	}

	// Create directory if needed
	dir := filepath.Dir(outputPath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("failed to create directory: %w", err)
	}

	// Write input to file
	if err := os.WriteFile(outputPath, []byte(input), 0644); err != nil {
		return fmt.Errorf("failed to write input file: %w", err)
	}

	return nil
}

// InputPath returns the standard path for a day's input file.
func InputPath(year, day int) string {
	return fmt.Sprintf("%d/day%02d/input.txt", year, day)
}

// EnsureInput downloads input if it doesn't exist.
func EnsureInput(year, day int) (string, error) {
	path := InputPath(year, day)

	// Check if file exists
	if _, err := os.Stat(path); err == nil {
		// File exists, read and return it
		data, err := os.ReadFile(path)
		if err != nil {
			return "", err
		}
		return strings.TrimRight(string(data), "\n"), nil
	}

	// File doesn't exist, fetch and save it
	if err := FetchAndSave(year, day, path); err != nil {
		return "", err
	}

	data, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	return strings.TrimRight(string(data), "\n"), nil
}
