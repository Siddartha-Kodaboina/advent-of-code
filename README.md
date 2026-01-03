# Advent of Code - Go Solutions

A complete Go setup for solving [Advent of Code](https://adventofcode.com/) puzzles with a full toolkit of utilities.

## Quick Start

```bash
# 1. Set up your session cookie (see Authentication below)
cp .env.example .env
# Edit .env and add your session cookie

# 2. Create a new day
make new year=2025 day=1

# 3. Fetch your input
make fetch year=2025 day=1

# 4. Read the problem at https://adventofcode.com/2025/day/1
#    Copy the example input into 2025/day01/example.txt

# 5. Write your solution in 2025/day01/solution.go

# 6. Test with example
make test year=2025 day=1

# 7. Run with real input
make run year=2025 day=1

# 8. Submit your answer
make submit year=2025 day=1 part=1
```

## Project Structure

```
advent-of-code/
├── Makefile                 # All commands
├── .env                     # Your AOC session cookie (git-ignored)
├── .env.example             # Template for .env
│
├── 2025/                    # Solutions organized by year
│   ├── day01/
│   │   ├── solution.go      # Your solution code
│   │   ├── solution_test.go # Tests
│   │   ├── input.txt        # Your puzzle input
│   │   └── example.txt      # Example from problem
│   ├── day02/
│   └── ...
│
├── pkg/aoc/                 # Toolkit
│   ├── parse/               # Input parsing
│   ├── grid/                # 2D grid utilities
│   ├── graph/               # Graph algorithms
│   ├── aocmath/             # Math utilities
│   ├── ds/                  # Data structures
│   └── helpers/             # Common helpers
│
├── pkg/aocapi/              # AOC website API
├── pkg/runner/              # Solution runner
├── pkg/utils/               # Logging & utilities
└── templates/               # Day templates
```

## Commands

| Command | Description |
|---------|-------------|
| `make new year=2025 day=1` | Create new day from template |
| `make fetch year=2025 day=1` | Download your puzzle input |
| `make run year=2025 day=1` | Run both parts |
| `make run year=2025 day=1 part=1` | Run only Part 1 |
| `make test year=2025 day=1` | Run tests |
| `make submit year=2025 day=1 part=1` | Submit answer |
| `make debug year=2025 day=1` | Run with debug output |
| `make help` | Show all commands |

## Authentication

To download inputs and submit answers, you need your AOC session cookie:

1. Go to [adventofcode.com](https://adventofcode.com) and log in
2. Open browser DevTools (F12)
3. Go to **Application** → **Cookies** → `https://adventofcode.com`
4. Copy the value of the `session` cookie
5. Create `.env` file:
   ```
   AOC_SESSION=your_session_cookie_here
   ```

⚠️ Never commit your `.env` file!

## Solving a Puzzle

### 1. Read the Problem
Go to `https://adventofcode.com/YEAR/day/DAY` and read the puzzle description.

### 2. Create the Day
```bash
make new year=2025 day=1
```

### 3. Fetch Your Input
```bash
make fetch year=2025 day=1
```

### 4. Copy Example Input
Copy the example from the problem description into `2025/day01/example.txt`.

### 5. Write Your Solution
Edit `2025/day01/solution.go`:

```go
func Part1(input string) any {
    lines := parse.Lines(input)

    // Your solution here

    return answer
}
```

### 6. Test with Example
```bash
make test year=2025 day=1
```

### 7. Run with Real Input
```bash
make run year=2025 day=1
```

### 8. Submit
```bash
make submit year=2025 day=1 part=1
```

## Toolkit Reference

### Input Parsing (`pkg/aoc/parse`)

```go
import "aoc/pkg/aoc/parse"

lines := parse.Lines(input)           // Split into lines
blocks := parse.Blocks(input)         // Split by blank lines
nums := parse.Ints("abc123def456")    // → [123, 456]
n := parse.Int("42")                  // Parse single int
words := parse.Words("a b c")         // → ["a", "b", "c"]
csv := parse.CSV("a, b, c")           // → ["a", "b", "c"]
grid := parse.Grid(input)             // → [][]rune
intGrid := parse.GridInt(input)       // → [][]int (for digit grids)
```

### Grid Utilities (`pkg/aoc/grid`)

```go
import "aoc/pkg/aoc/grid"

g := grid.New(input)                  // Parse grid from input
g.Get(x, y)                           // Get value at position
g.Set(x, y, '#')                      // Set value
g.InBounds(x, y)                      // Check bounds
g.Neighbors4(x, y)                    // Get 4 cardinal neighbors
g.Neighbors8(x, y)                    // Get 8 neighbors (with diagonals)
g.Find('#')                           // Find first occurrence
g.FindAll('#')                        // Find all occurrences
g.Clone()                             // Deep copy
g.Rotate90()                          // Rotate 90° clockwise
g.FlipH(), g.FlipV()                  // Flip horizontal/vertical
g.Print()                             // Print to stdout

// Directions
grid.Up, grid.Down, grid.Left, grid.Right
grid.Dirs4                            // All 4 cardinal directions
grid.Dirs8                            // All 8 directions
```

### Graph Algorithms (`pkg/aoc/graph`)

```go
import "aoc/pkg/aoc/graph"

// BFS - find shortest path
result := graph.BFS(start,
    func(n Node) []Node { return neighbors(n) },
    func(n Node) bool { return n == goal })
// result.Found, result.Distance, result.Path

// Dijkstra - weighted shortest path
result := graph.Dijkstra(start,
    func(n Node) []struct{Node; Cost int} { ... },
    func(n Node) bool { return n == goal })

// A* - heuristic search
result := graph.AStar(start,
    func(n Node) []struct{Node; Cost int} { ... },
    func(n Node) int { return heuristic(n) },
    func(n Node) bool { return n == goal })

// DFS - depth-first traversal
graph.DFS(start, neighbors, func(n Node) bool {
    // visit node, return false to stop
    return true
})
```

### Math Utilities (`pkg/aoc/aocmath`)

```go
import "aoc/pkg/aoc/aocmath"

aocmath.GCD(a, b)             // Greatest common divisor
aocmath.LCM(a, b)             // Least common multiple
aocmath.LCMSlice([]int{...})  // LCM of slice
aocmath.Abs(n)                // Absolute value
aocmath.Sign(n)               // -1, 0, or 1
aocmath.Clamp(n, lo, hi)      // Constrain to range
aocmath.Pow(base, exp)        // Integer power
aocmath.ModPow(b, e, m)       // Modular exponentiation
aocmath.IsPrime(n)            // Primality test
aocmath.Factors(n)            // All factors
aocmath.PrimeFactors(n)       // Prime factorization
```

### Data Structures (`pkg/aoc/ds`)

```go
import "aoc/pkg/aoc/ds"

// Set
set := ds.NewSet[int]()
set.Add(1)
set.Contains(1)               // true
set.Remove(1)
set.Union(other)
set.Intersect(other)
set.ToSlice()

// Priority Queue (min-heap)
pq := ds.NewPQ[State]()
pq.Push(item, priority)
item, priority, ok := pq.Pop()
pq.Len()

// Max Priority Queue
mpq := ds.NewMaxPQ[State]()

// Deque (double-ended queue)
dq := ds.NewDeque[int]()
dq.PushFront(1)
dq.PushBack(2)
dq.PopFront()
dq.PopBack()

// Counter (frequency map)
cnt := ds.NewCounterFrom(items)
cnt.Get(item)
cnt.MostCommon(n)
```

### Common Helpers (`pkg/aoc/helpers`)

```go
import "aoc/pkg/aoc/helpers"

helpers.Manhattan(x1, y1, x2, y2)
helpers.InBounds(x, y, width, height)
helpers.Sum([]int{1,2,3})         // 6
helpers.Product([]int{2,3,4})     // 24
helpers.Min(a, b), helpers.Max(a, b)
helpers.MinSlice(nums), helpers.MaxSlice(nums)
helpers.Range(0, 5)               // [0,1,2,3,4]
helpers.Reverse(slice)
helpers.Contains(slice, item)
helpers.Map(slice, func(x T) U)
helpers.Filter(slice, func(x T) bool)
helpers.Unique(slice)
helpers.Chunk(slice, size)
helpers.Keys(map), helpers.Values(map)
```

### Debugging (`pkg/utils`)

```go
import "aoc/pkg/utils"

// Debug output (only shows when DEBUG=1)
utils.Debug("value: %d", x)
utils.Trace("data", myStruct)     // Pretty-print JSON
utils.TraceGrid("grid", grid)     // Print 2D grid

// Timing
timer := utils.StartTimer()
// ... work ...
fmt.Println(timer.Elapsed())      // "1.23ms"

// Assertions
utils.Assert(x > 0, "x must be positive")

// File reading
input := utils.ReadFile("input.txt")
```

Run with debug output:
```bash
DEBUG=1 make run year=2025 day=1
```

## Tips

### Testing Strategy
1. Always test with the example first
2. Update expected values in `solution_test.go`
3. Use `go test -v` for verbose output
4. Use benchmarks: `go test -bench=.`

### Common Patterns

**Iterate over grid:**
```go
g := grid.New(input)
g.Each(func(x, y int, val rune) {
    // process each cell
})
```

**BFS on grid:**
```go
type Pos struct { X, Y int }
g := grid.New(input)
start, _ := g.FindP('S')

result := graph.BFS(start,
    func(p Pos) []Pos {
        var neighbors []Pos
        for _, n := range g.Neighbors4P(p) {
            if g.GetP(n) != '#' {
                neighbors = append(neighbors, Pos{n.X, n.Y})
            }
        }
        return neighbors
    },
    func(p Pos) bool { return g.Get(p.X, p.Y) == 'E' })
```

**Parse numbers from lines:**
```go
for _, line := range parse.Lines(input) {
    nums := parse.Ints(line)
    // nums contains all integers from the line
}
```

## License

MIT
