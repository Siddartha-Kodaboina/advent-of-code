// Package grid provides 2D grid utilities for Advent of Code puzzles.
package grid

import (
	"fmt"
	"strings"
)

// Point represents a 2D coordinate.
type Point struct {
	X, Y int
}

// Add returns the sum of two points.
func (p Point) Add(other Point) Point {
	return Point{p.X + other.X, p.Y + other.Y}
}

// Sub returns the difference of two points.
func (p Point) Sub(other Point) Point {
	return Point{p.X - other.X, p.Y - other.Y}
}

// Scale multiplies the point by a scalar.
func (p Point) Scale(n int) Point {
	return Point{p.X * n, p.Y * n}
}

// Manhattan returns the Manhattan distance from origin.
func (p Point) Manhattan() int {
	return abs(p.X) + abs(p.Y)
}

// ManhattanTo returns the Manhattan distance to another point.
func (p Point) ManhattanTo(other Point) int {
	return abs(p.X-other.X) + abs(p.Y-other.Y)
}

// Direction constants
var (
	Up        = Point{0, -1}
	Down      = Point{0, 1}
	Left      = Point{-1, 0}
	Right     = Point{1, 0}
	UpLeft    = Point{-1, -1}
	UpRight   = Point{1, -1}
	DownLeft  = Point{-1, 1}
	DownRight = Point{1, 1}
)

// Dirs4 contains the four cardinal directions.
var Dirs4 = []Point{Up, Down, Left, Right}

// Dirs8 contains all eight directions.
var Dirs8 = []Point{Up, Down, Left, Right, UpLeft, UpRight, DownLeft, DownRight}

// Grid represents a 2D grid of runes.
type Grid struct {
	Data   [][]rune
	Width  int
	Height int
}

// New creates a grid from input string.
func New(input string) *Grid {
	lines := strings.Split(strings.TrimSpace(input), "\n")
	height := len(lines)
	if height == 0 {
		return &Grid{Data: [][]rune{}, Width: 0, Height: 0}
	}
	width := len(lines[0])
	data := make([][]rune, height)
	for i, line := range lines {
		data[i] = []rune(line)
	}
	return &Grid{Data: data, Width: width, Height: height}
}

// NewEmpty creates an empty grid with the given dimensions.
func NewEmpty(width, height int, fill rune) *Grid {
	data := make([][]rune, height)
	for i := range data {
		data[i] = make([]rune, width)
		for j := range data[i] {
			data[i][j] = fill
		}
	}
	return &Grid{Data: data, Width: width, Height: height}
}

// Get returns the value at (x, y), or zero rune if out of bounds.
func (g *Grid) Get(x, y int) rune {
	if !g.InBounds(x, y) {
		return 0
	}
	return g.Data[y][x]
}

// GetP returns the value at a Point.
func (g *Grid) GetP(p Point) rune {
	return g.Get(p.X, p.Y)
}

// GetOr returns the value at (x, y), or defaultVal if out of bounds.
func (g *Grid) GetOr(x, y int, defaultVal rune) rune {
	if !g.InBounds(x, y) {
		return defaultVal
	}
	return g.Data[y][x]
}

// Set sets the value at (x, y). Panics if out of bounds.
func (g *Grid) Set(x, y int, val rune) {
	g.Data[y][x] = val
}

// SetP sets the value at a Point.
func (g *Grid) SetP(p Point, val rune) {
	g.Set(p.X, p.Y, val)
}

// SetSafe sets the value at (x, y) if in bounds.
func (g *Grid) SetSafe(x, y int, val rune) bool {
	if !g.InBounds(x, y) {
		return false
	}
	g.Data[y][x] = val
	return true
}

// InBounds checks if (x, y) is within the grid.
func (g *Grid) InBounds(x, y int) bool {
	return x >= 0 && x < g.Width && y >= 0 && y < g.Height
}

// InBoundsP checks if a Point is within the grid.
func (g *Grid) InBoundsP(p Point) bool {
	return g.InBounds(p.X, p.Y)
}

// Neighbors4 returns the four cardinal neighbors of (x, y).
func (g *Grid) Neighbors4(x, y int) []Point {
	result := make([]Point, 0, 4)
	for _, d := range Dirs4 {
		nx, ny := x+d.X, y+d.Y
		if g.InBounds(nx, ny) {
			result = append(result, Point{nx, ny})
		}
	}
	return result
}

// Neighbors4P returns the four cardinal neighbors of a Point.
func (g *Grid) Neighbors4P(p Point) []Point {
	return g.Neighbors4(p.X, p.Y)
}

// Neighbors8 returns all eight neighbors of (x, y).
func (g *Grid) Neighbors8(x, y int) []Point {
	result := make([]Point, 0, 8)
	for _, d := range Dirs8 {
		nx, ny := x+d.X, y+d.Y
		if g.InBounds(nx, ny) {
			result = append(result, Point{nx, ny})
		}
	}
	return result
}

// Neighbors8P returns all eight neighbors of a Point.
func (g *Grid) Neighbors8P(p Point) []Point {
	return g.Neighbors8(p.X, p.Y)
}

// Find returns the first position of val, or (-1, -1) if not found.
func (g *Grid) Find(val rune) (int, int) {
	for y := 0; y < g.Height; y++ {
		for x := 0; x < g.Width; x++ {
			if g.Data[y][x] == val {
				return x, y
			}
		}
	}
	return -1, -1
}

// FindP returns the first position of val as a Point.
func (g *Grid) FindP(val rune) (Point, bool) {
	x, y := g.Find(val)
	if x == -1 {
		return Point{}, false
	}
	return Point{x, y}, true
}

// FindAll returns all positions of val.
func (g *Grid) FindAll(val rune) []Point {
	var result []Point
	for y := 0; y < g.Height; y++ {
		for x := 0; x < g.Width; x++ {
			if g.Data[y][x] == val {
				result = append(result, Point{x, y})
			}
		}
	}
	return result
}

// Count returns the number of occurrences of val.
func (g *Grid) Count(val rune) int {
	count := 0
	for y := 0; y < g.Height; y++ {
		for x := 0; x < g.Width; x++ {
			if g.Data[y][x] == val {
				count++
			}
		}
	}
	return count
}

// Each iterates over all cells, calling fn(x, y, value).
func (g *Grid) Each(fn func(x, y int, val rune)) {
	for y := 0; y < g.Height; y++ {
		for x := 0; x < g.Width; x++ {
			fn(x, y, g.Data[y][x])
		}
	}
}

// EachP iterates over all cells, calling fn(Point, value).
func (g *Grid) EachP(fn func(p Point, val rune)) {
	for y := 0; y < g.Height; y++ {
		for x := 0; x < g.Width; x++ {
			fn(Point{x, y}, g.Data[y][x])
		}
	}
}

// Clone returns a deep copy of the grid.
func (g *Grid) Clone() *Grid {
	data := make([][]rune, g.Height)
	for i, row := range g.Data {
		data[i] = make([]rune, len(row))
		copy(data[i], row)
	}
	return &Grid{Data: data, Width: g.Width, Height: g.Height}
}

// Rotate90 returns a new grid rotated 90 degrees clockwise.
func (g *Grid) Rotate90() *Grid {
	newData := make([][]rune, g.Width)
	for i := range newData {
		newData[i] = make([]rune, g.Height)
		for j := 0; j < g.Height; j++ {
			newData[i][j] = g.Data[g.Height-1-j][i]
		}
	}
	return &Grid{Data: newData, Width: g.Height, Height: g.Width}
}

// Rotate180 returns a new grid rotated 180 degrees.
func (g *Grid) Rotate180() *Grid {
	newData := make([][]rune, g.Height)
	for i := range newData {
		newData[i] = make([]rune, g.Width)
		for j := 0; j < g.Width; j++ {
			newData[i][j] = g.Data[g.Height-1-i][g.Width-1-j]
		}
	}
	return &Grid{Data: newData, Width: g.Width, Height: g.Height}
}

// Rotate270 returns a new grid rotated 270 degrees clockwise (90 counter-clockwise).
func (g *Grid) Rotate270() *Grid {
	newData := make([][]rune, g.Width)
	for i := range newData {
		newData[i] = make([]rune, g.Height)
		for j := 0; j < g.Height; j++ {
			newData[i][j] = g.Data[j][g.Width-1-i]
		}
	}
	return &Grid{Data: newData, Width: g.Height, Height: g.Width}
}

// FlipH returns a new grid flipped horizontally.
func (g *Grid) FlipH() *Grid {
	newData := make([][]rune, g.Height)
	for i := range newData {
		newData[i] = make([]rune, g.Width)
		for j := 0; j < g.Width; j++ {
			newData[i][j] = g.Data[i][g.Width-1-j]
		}
	}
	return &Grid{Data: newData, Width: g.Width, Height: g.Height}
}

// FlipV returns a new grid flipped vertically.
func (g *Grid) FlipV() *Grid {
	newData := make([][]rune, g.Height)
	for i := range newData {
		newData[i] = make([]rune, g.Width)
		copy(newData[i], g.Data[g.Height-1-i])
	}
	return &Grid{Data: newData, Width: g.Width, Height: g.Height}
}

// String returns the grid as a string.
func (g *Grid) String() string {
	var sb strings.Builder
	for _, row := range g.Data {
		sb.WriteString(string(row))
		sb.WriteRune('\n')
	}
	return sb.String()
}

// Print prints the grid to stdout.
func (g *Grid) Print() {
	fmt.Print(g.String())
}

// Row returns a copy of row y.
func (g *Grid) Row(y int) []rune {
	if y < 0 || y >= g.Height {
		return nil
	}
	result := make([]rune, g.Width)
	copy(result, g.Data[y])
	return result
}

// Col returns column x.
func (g *Grid) Col(x int) []rune {
	if x < 0 || x >= g.Width {
		return nil
	}
	result := make([]rune, g.Height)
	for y := 0; y < g.Height; y++ {
		result[y] = g.Data[y][x]
	}
	return result
}

// SubGrid extracts a portion of the grid.
func (g *Grid) SubGrid(x, y, width, height int) *Grid {
	newData := make([][]rune, height)
	for i := 0; i < height; i++ {
		newData[i] = make([]rune, width)
		for j := 0; j < width; j++ {
			newData[i][j] = g.GetOr(x+j, y+i, ' ')
		}
	}
	return &Grid{Data: newData, Width: width, Height: height}
}

// Fill fills the entire grid with a value.
func (g *Grid) Fill(val rune) {
	for y := 0; y < g.Height; y++ {
		for x := 0; x < g.Width; x++ {
			g.Data[y][x] = val
		}
	}
}

// Replace replaces all occurrences of old with new.
func (g *Grid) Replace(old, new rune) int {
	count := 0
	for y := 0; y < g.Height; y++ {
		for x := 0; x < g.Width; x++ {
			if g.Data[y][x] == old {
				g.Data[y][x] = new
				count++
			}
		}
	}
	return count
}

func abs(n int) int {
	if n < 0 {
		return -n
	}
	return n
}

// IntGrid represents a 2D grid of integers.
type IntGrid struct {
	Data   [][]int
	Width  int
	Height int
}

// NewIntGrid creates an integer grid from input (each char is a digit).
func NewIntGrid(input string) *IntGrid {
	lines := strings.Split(strings.TrimSpace(input), "\n")
	height := len(lines)
	if height == 0 {
		return &IntGrid{Data: [][]int{}, Width: 0, Height: 0}
	}
	width := len(lines[0])
	data := make([][]int, height)
	for i, line := range lines {
		data[i] = make([]int, len(line))
		for j, ch := range line {
			data[i][j] = int(ch - '0')
		}
	}
	return &IntGrid{Data: data, Width: width, Height: height}
}

// Get returns the value at (x, y), or -1 if out of bounds.
func (g *IntGrid) Get(x, y int) int {
	if !g.InBounds(x, y) {
		return -1
	}
	return g.Data[y][x]
}

// GetP returns the value at a Point.
func (g *IntGrid) GetP(p Point) int {
	return g.Get(p.X, p.Y)
}

// Set sets the value at (x, y).
func (g *IntGrid) Set(x, y, val int) {
	g.Data[y][x] = val
}

// InBounds checks if (x, y) is within the grid.
func (g *IntGrid) InBounds(x, y int) bool {
	return x >= 0 && x < g.Width && y >= 0 && y < g.Height
}

// InBoundsP checks if a Point is within the grid.
func (g *IntGrid) InBoundsP(p Point) bool {
	return g.InBounds(p.X, p.Y)
}

// Neighbors4 returns the four cardinal neighbors.
func (g *IntGrid) Neighbors4(x, y int) []Point {
	result := make([]Point, 0, 4)
	for _, d := range Dirs4 {
		nx, ny := x+d.X, y+d.Y
		if g.InBounds(nx, ny) {
			result = append(result, Point{nx, ny})
		}
	}
	return result
}

// Clone returns a deep copy.
func (g *IntGrid) Clone() *IntGrid {
	data := make([][]int, g.Height)
	for i, row := range g.Data {
		data[i] = make([]int, len(row))
		copy(data[i], row)
	}
	return &IntGrid{Data: data, Width: g.Width, Height: g.Height}
}
