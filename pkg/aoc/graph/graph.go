// Package graph provides graph algorithms for Advent of Code puzzles.
package graph

import (
	"aoc/pkg/aoc/ds"
)

// BFSResult contains the result of a BFS search.
type BFSResult[T comparable] struct {
	Found    bool
	Distance int
	Path     []T
}

// BFS performs breadth-first search from start.
// neighbors: function that returns adjacent nodes
// isGoal: function that returns true if node is the goal
func BFS[T comparable](start T, neighbors func(T) []T, isGoal func(T) bool) BFSResult[T] {
	type state struct {
		node T
		dist int
	}

	queue := ds.NewDeque[state]()
	queue.PushBack(state{start, 0})
	visited := ds.NewSet[T]()
	visited.Add(start)
	parent := make(map[any]any)

	for !queue.IsEmpty() {
		curr, _ := queue.PopFront()

		if isGoal(curr.node) {
			// Reconstruct path
			path := []T{curr.node}
			node := any(curr.node)
			for node != any(start) {
				node = parent[node]
				path = append([]T{node.(T)}, path...)
			}
			return BFSResult[T]{Found: true, Distance: curr.dist, Path: path}
		}

		for _, next := range neighbors(curr.node) {
			if !visited.Contains(next) {
				visited.Add(next)
				parent[any(next)] = any(curr.node)
				queue.PushBack(state{next, curr.dist + 1})
			}
		}
	}

	return BFSResult[T]{Found: false}
}

// BFSAll returns distances to all reachable nodes from start.
func BFSAll[T comparable](start T, neighbors func(T) []T) map[T]int {
	type state struct {
		node T
		dist int
	}

	distances := make(map[T]int)
	queue := ds.NewDeque[state]()
	queue.PushBack(state{start, 0})
	visited := ds.NewSet[T]()
	visited.Add(start)
	distances[start] = 0

	for !queue.IsEmpty() {
		curr, _ := queue.PopFront()

		for _, next := range neighbors(curr.node) {
			if !visited.Contains(next) {
				visited.Add(next)
				distances[next] = curr.dist + 1
				queue.PushBack(state{next, curr.dist + 1})
			}
		}
	}

	return distances
}

// DFS performs depth-first search from start.
// visit: function called for each visited node, return false to stop
func DFS[T comparable](start T, neighbors func(T) []T, visit func(T) bool) {
	visited := ds.NewSet[T]()
	var dfsHelper func(T) bool
	dfsHelper = func(node T) bool {
		if visited.Contains(node) {
			return true
		}
		visited.Add(node)
		if !visit(node) {
			return false
		}
		for _, next := range neighbors(node) {
			if !dfsHelper(next) {
				return false
			}
		}
		return true
	}
	dfsHelper(start)
}

// DFSIterative performs non-recursive DFS.
func DFSIterative[T comparable](start T, neighbors func(T) []T, visit func(T) bool) {
	visited := ds.NewSet[T]()
	stack := []T{start}

	for len(stack) > 0 {
		node := stack[len(stack)-1]
		stack = stack[:len(stack)-1]

		if visited.Contains(node) {
			continue
		}
		visited.Add(node)

		if !visit(node) {
			return
		}

		for _, next := range neighbors(node) {
			if !visited.Contains(next) {
				stack = append(stack, next)
			}
		}
	}
}

// DijkstraResult contains the result of Dijkstra's algorithm.
type DijkstraResult[T comparable] struct {
	Found    bool
	Distance int
	Path     []T
}

// Dijkstra finds the shortest path in a weighted graph.
// neighbors: returns adjacent nodes with their edge costs
// isGoal: returns true if node is the goal
func Dijkstra[T comparable](start T, neighbors func(T) []struct {
	Node T
	Cost int
}, isGoal func(T) bool) DijkstraResult[T] {
	pq := ds.NewPQ[T]()
	pq.Push(start, 0)
	dist := make(map[any]int)
	dist[any(start)] = 0
	parent := make(map[any]any)

	for !pq.IsEmpty() {
		curr, currDist, _ := pq.Pop()

		// Skip if we've found a better path
		if d, ok := dist[any(curr)]; ok && currDist > d {
			continue
		}

		if isGoal(curr) {
			// Reconstruct path
			path := []T{curr}
			node := any(curr)
			for node != any(start) {
				node = parent[node]
				path = append([]T{node.(T)}, path...)
			}
			return DijkstraResult[T]{Found: true, Distance: currDist, Path: path}
		}

		for _, edge := range neighbors(curr) {
			newDist := currDist + edge.Cost
			if d, ok := dist[any(edge.Node)]; !ok || newDist < d {
				dist[any(edge.Node)] = newDist
				parent[any(edge.Node)] = any(curr)
				pq.Push(edge.Node, newDist)
			}
		}
	}

	return DijkstraResult[T]{Found: false}
}

// DijkstraAll returns shortest distances to all reachable nodes.
func DijkstraAll[T comparable](start T, neighbors func(T) []struct {
	Node T
	Cost int
}) map[T]int {
	pq := ds.NewPQ[T]()
	pq.Push(start, 0)
	dist := make(map[T]int)
	dist[start] = 0

	for !pq.IsEmpty() {
		curr, currDist, _ := pq.Pop()

		if d, ok := dist[curr]; ok && currDist > d {
			continue
		}

		for _, edge := range neighbors(curr) {
			newDist := currDist + edge.Cost
			if d, ok := dist[edge.Node]; !ok || newDist < d {
				dist[edge.Node] = newDist
				pq.Push(edge.Node, newDist)
			}
		}
	}

	return dist
}

// AStarResult contains the result of A* search.
type AStarResult[T comparable] struct {
	Found    bool
	Distance int
	Path     []T
}

// AStar finds the shortest path using A* algorithm.
// neighbors: returns adjacent nodes with their edge costs
// heuristic: estimates distance from node to goal (must not overestimate)
// isGoal: returns true if node is the goal
func AStar[T comparable](start T, neighbors func(T) []struct {
	Node T
	Cost int
}, heuristic func(T) int, isGoal func(T) bool) AStarResult[T] {
	pq := ds.NewPQ[T]()
	pq.Push(start, heuristic(start))
	gScore := make(map[any]int)
	gScore[any(start)] = 0
	parent := make(map[any]any)

	for !pq.IsEmpty() {
		curr, _, _ := pq.Pop()
		currG := gScore[any(curr)]

		if isGoal(curr) {
			// Reconstruct path
			path := []T{curr}
			node := any(curr)
			for node != any(start) {
				node = parent[node]
				path = append([]T{node.(T)}, path...)
			}
			return AStarResult[T]{Found: true, Distance: currG, Path: path}
		}

		for _, edge := range neighbors(curr) {
			tentativeG := currG + edge.Cost
			if g, ok := gScore[any(edge.Node)]; !ok || tentativeG < g {
				gScore[any(edge.Node)] = tentativeG
				parent[any(edge.Node)] = any(curr)
				fScore := tentativeG + heuristic(edge.Node)
				pq.Push(edge.Node, fScore)
			}
		}
	}

	return AStarResult[T]{Found: false}
}

// TopologicalSort returns nodes in topological order.
// Returns nil if the graph has a cycle.
func TopologicalSort[T comparable](nodes []T, edges map[T][]T) []T {
	inDegree := make(map[T]int)
	for _, node := range nodes {
		inDegree[node] = 0
	}
	for _, neighbors := range edges {
		for _, neighbor := range neighbors {
			inDegree[neighbor]++
		}
	}

	queue := ds.NewDeque[T]()
	for node, degree := range inDegree {
		if degree == 0 {
			queue.PushBack(node)
		}
	}

	var result []T
	for !queue.IsEmpty() {
		node, _ := queue.PopFront()
		result = append(result, node)

		for _, neighbor := range edges[node] {
			inDegree[neighbor]--
			if inDegree[neighbor] == 0 {
				queue.PushBack(neighbor)
			}
		}
	}

	if len(result) != len(nodes) {
		return nil // cycle detected
	}
	return result
}

// ConnectedComponents returns all connected components.
func ConnectedComponents[T comparable](nodes []T, neighbors func(T) []T) [][]T {
	visited := ds.NewSet[T]()
	var components [][]T

	for _, node := range nodes {
		if visited.Contains(node) {
			continue
		}

		var component []T
		DFS(node, neighbors, func(n T) bool {
			if visited.Contains(n) {
				return true
			}
			visited.Add(n)
			component = append(component, n)
			return true
		})
		components = append(components, component)
	}

	return components
}

// FloydWarshall computes all-pairs shortest paths.
// Returns distance matrix where dist[i][j] is shortest path from node i to node j.
// Returns nil for nodes[i] to nodes[j] if no path exists.
func FloydWarshall(n int, edges []struct {
	From, To, Cost int
}) [][]int {
	const INF = 1 << 30

	dist := make([][]int, n)
	for i := range dist {
		dist[i] = make([]int, n)
		for j := range dist[i] {
			if i == j {
				dist[i][j] = 0
			} else {
				dist[i][j] = INF
			}
		}
	}

	for _, e := range edges {
		if e.Cost < dist[e.From][e.To] {
			dist[e.From][e.To] = e.Cost
		}
	}

	for k := 0; k < n; k++ {
		for i := 0; i < n; i++ {
			for j := 0; j < n; j++ {
				if dist[i][k] != INF && dist[k][j] != INF {
					if dist[i][k]+dist[k][j] < dist[i][j] {
						dist[i][j] = dist[i][k] + dist[k][j]
					}
				}
			}
		}
	}

	return dist
}
