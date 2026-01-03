// Package utils provides utility functions for Advent of Code solutions.
package utils

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

var debugEnabled = os.Getenv("DEBUG") == "1" || os.Getenv("DEBUG") == "true"

// EnableDebug enables debug logging programmatically.
func EnableDebug() {
	debugEnabled = true
}

// DisableDebug disables debug logging programmatically.
func DisableDebug() {
	debugEnabled = false
}

// IsDebugEnabled returns true if debug logging is enabled.
func IsDebugEnabled() bool {
	return debugEnabled
}

// Debug prints a formatted message if DEBUG=1 is set.
func Debug(format string, args ...any) {
	if debugEnabled {
		fmt.Printf("[DEBUG] "+format+"\n", args...)
	}
}

// Debugln prints a message if DEBUG=1 is set.
func Debugln(args ...any) {
	if debugEnabled {
		fmt.Print("[DEBUG] ")
		fmt.Println(args...)
	}
}

// Trace pretty-prints a value for debugging.
func Trace(label string, v any) {
	if debugEnabled {
		data, err := json.MarshalIndent(v, "", "  ")
		if err != nil {
			fmt.Printf("[TRACE] %s: %v\n", label, v)
		} else {
			fmt.Printf("[TRACE] %s:\n%s\n", label, string(data))
		}
	}
}

// TraceGrid prints a 2D grid for debugging.
func TraceGrid[T any](label string, grid [][]T) {
	if debugEnabled {
		fmt.Printf("[TRACE] %s:\n", label)
		for _, row := range grid {
			for _, cell := range row {
				fmt.Printf("%v", cell)
			}
			fmt.Println()
		}
	}
}

// Log prints a message (always, regardless of DEBUG).
func Log(format string, args ...any) {
	fmt.Printf(format+"\n", args...)
}

// ReadFile reads a file relative to the calling solution's directory.
func ReadFile(filename string) string {
	// Try current directory first
	data, err := os.ReadFile(filename)
	if err == nil {
		return strings.TrimRight(string(data), "\n")
	}

	// Try with explicit path if provided
	if filepath.IsAbs(filename) {
		data, err = os.ReadFile(filename)
		if err != nil {
			panic(fmt.Sprintf("ReadFile: failed to read %s: %v", filename, err))
		}
		return strings.TrimRight(string(data), "\n")
	}

	panic(fmt.Sprintf("ReadFile: failed to read %s: %v", filename, err))
}

// ReadFileRaw reads a file without trimming.
func ReadFileRaw(filename string) string {
	data, err := os.ReadFile(filename)
	if err != nil {
		panic(fmt.Sprintf("ReadFileRaw: failed to read %s: %v", filename, err))
	}
	return string(data)
}

// MustReadFile reads a file and panics on error (alias for ReadFile).
func MustReadFile(filename string) string {
	return ReadFile(filename)
}

// FileExists checks if a file exists.
func FileExists(filename string) bool {
	_, err := os.Stat(filename)
	return err == nil
}

// Assert panics if condition is false.
func Assert(condition bool, msg string) {
	if !condition {
		panic("Assertion failed: " + msg)
	}
}

// Assertf panics with formatted message if condition is false.
func Assertf(condition bool, format string, args ...any) {
	if !condition {
		panic(fmt.Sprintf("Assertion failed: "+format, args...))
	}
}

// Must panics if err is not nil, otherwise returns v.
func Must[T any](v T, err error) T {
	if err != nil {
		panic(err)
	}
	return v
}

// Timer helps measure execution time.
type Timer struct {
	start time.Time
}

// StartTimer creates a new timer.
func StartTimer() *Timer {
	return &Timer{start: time.Now()}
}

// Elapsed returns the elapsed duration as a string.
func (t *Timer) Elapsed() string {
	elapsed := time.Since(t.start)
	if elapsed < time.Microsecond {
		return fmt.Sprintf("%dns", elapsed.Nanoseconds())
	}
	if elapsed < time.Millisecond {
		return fmt.Sprintf("%.2fµs", float64(elapsed.Nanoseconds())/1000)
	}
	if elapsed < time.Second {
		return fmt.Sprintf("%.2fms", float64(elapsed.Nanoseconds())/1000000)
	}
	return fmt.Sprintf("%.2fs", elapsed.Seconds())
}

// ElapsedMs returns elapsed time in milliseconds.
func (t *Timer) ElapsedMs() float64 {
	return float64(time.Since(t.start).Nanoseconds()) / 1000000
}

// ElapsedDuration returns the elapsed time.Duration.
func (t *Timer) ElapsedDuration() time.Duration {
	return time.Since(t.start)
}
