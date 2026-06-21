package domain

import "container/heap"

// PositionWithCost wraps Position with cost information for A*
type PositionWithCost struct {
	Pos       Position
	Cost      int // g cost: distance from start
	TotalCost int // f cost: g + h
}

type PositionWithDirection struct {
	Position
	DirectionFrom Position
}

// PriorityQueue implements heap.Interface for PositionWithCost slice
type PriorityQueue []*PositionWithCost

func (pq PriorityQueue) Len() int { return len(pq) }

func (pq PriorityQueue) Less(i, j int) bool {
	return pq[i].TotalCost < pq[j].TotalCost
}

func (pq PriorityQueue) Swap(i, j int) {
	pq[i], pq[j] = pq[j], pq[i]
}

func (pq *PriorityQueue) Push(x any) {
	item := x.(*PositionWithCost)
	*pq = append(*pq, item)
}

func (pq *PriorityQueue) Pop() any {
	old := *pq
	n := len(old)
	item := old[n-1]
	*pq = old[0 : n-1]
	return item
}

// 4-directional movement (no diagonals)
var CARDINAL_DIRECTIONS = []Position{{0, 1}, {0, -1}, {1, 0}, {-1, 0}} // cardinal
// 8-directional movement (including diagonals)
var DIAGONAL_DIRECTIONS = append(CARDINAL_DIRECTIONS, []Position{{1, 1}, {1, -1}, {-1, 1}, {-1, -1}}...)

func FindDiagonal(start, end Position, obstacles *ObstaclesGrid, turnPenalty int) []Position {
	return AStar(start, end, obstacles, DIAGONAL_DIRECTIONS, turnPenalty)
}

func Find(start, end Position, obstacles *ObstaclesGrid, turnPenalty int) []Position {
	return AStar(start, end, obstacles, CARDINAL_DIRECTIONS, turnPenalty)
}

// AStar finds the shortest path from start to end avoiding obstacles.
// obstacles is a 2D boolean array where obstacles[y][x] = true means the cell is blocked.
// Returns the path as a slice of Positions from start to end (inclusive), or nil if no path found.
func AStar(start, end Position, obstacles *ObstaclesGrid, directions []Position, turnPenalties ...int) []Position {
	if obstacles == nil {
		return nil
	}
	turnPenalty := 0
	if len(turnPenalties) > 0 {
		turnPenalty = turnPenalties[0]
	}
	rows := obstacles.Rows
	cols := obstacles.Cols

	// Check if start or end is out of bounds
	if start.Y < 0 || start.Y >= rows || start.X < 0 || start.X >= cols {
		return nil
	}
	if end.Y < 0 || end.Y >= rows || end.X < 0 || end.X >= cols {
		return nil
	}

	// Check if start or end is blocked
	if obstacles.IsObstacle(start) {
		return nil
	}
	if obstacles.IsObstacle(end) {
		return nil
	}

	// If start equals end, return just the start position
	if start == end {
		return []Position{start}
	}

	// gCost[y][x] = cost from start to (x,y)
	gCost := make([][]int, rows)
	for y := range gCost {
		gCost[y] = make([]int, cols)
		for x := range gCost[y] {
			gCost[y][x] = -1 // -1 means unvisited
		}
	}

	// parent[y][x] = parent position of (x,y) in the path
	parent := make([][]Position, rows)
	for y := range parent {
		parent[y] = make([]Position, cols)
	}

	// Initialize start position
	gCost[start.Y][start.X] = 0

	// Priority queue for A*
	pq := make(PriorityQueue, 0)
	heap.Init(&pq)
	heap.Push(&pq, &PositionWithCost{
		Pos:       start,
		Cost:      0,
		TotalCost: CalcManhattanDist3D(start, end, int(obstacles.Get(start)), int(obstacles.Get(end))),
	})

	for pq.Len() > 0 {
		// Get the position with lowest total cost
		current := heap.Pop(&pq).(*PositionWithCost)

		// If we reached the end, reconstruct the path
		if current.Pos == end {
			return reconstructPath(parent, start, end)
		}

		currParent := parent[current.Pos.Y][current.Pos.X]
		directionFromParent := current.Pos.Sub(currParent)
		// Explore neighbors
		for _, dir := range directions {
			next := Position{
				X: current.Pos.X + dir.X,
				Y: current.Pos.Y + dir.Y,
			}

			turnCost := 0
			if dir != directionFromParent {
				turnCost = turnPenalty
			}

			// Check bounds
			if next.Y < 0 || next.Y >= rows || next.X < 0 || next.X >= cols {
				continue
			}

			// Check if obstacle or already visited
			if obstacles.IsObstacle(next) {
				continue
			}
			if gCost[next.Y][next.X] != -1 {
				continue
			}

			// Calculate cost (1 for cardinal, sqrt(2) ≈ 1 for diagonal using Manhattan)
			newCost := current.Cost + 1 + turnCost

			// Update if better path found
			if gCost[next.Y][next.X] == -1 || newCost < gCost[next.Y][next.X] {
				gCost[next.Y][next.X] = newCost
				parent[next.Y][next.X] = current.Pos
				heap.Push(&pq, &PositionWithCost{
					Pos:       next,
					Cost:      newCost,
					TotalCost: newCost + CalcManhattanDist3D(next, end, int(obstacles.Get(next)), int(obstacles.Get(end))),
				})
			}
		}
	}

	// No path found
	return nil
}

// reconstructPath builds the path from start to end using the parent map
func reconstructPath(parent [][]Position, start, end Position) []Position {
	var path []Position

	// Build path backwards from end to start
	current := end
	for current != start {
		path = append(path, current)
		current = parent[current.Y][current.X]
	}
	path = append(path, start)

	// Reverse to get path from start to end
	for i, j := 0, len(path)-1; i < j; i, j = i+1, j-1 {
		path[i], path[j] = path[j], path[i]
	}

	return path
}

// NextStepToward returns the next cardinal step for a monster to reach a player's
// immediate vicinity (distance 0 or 1). It uses the given dirPattern to determine
// which relative moves are allowed in one turn.
func NextStepToward(a, b Position, mp *Map, allowedTypes []TileType, dirPattern []Position) (Position, bool) {
	if a == b {
		return a, false
	}

	// Target is reachable if it is the player's position or adjacent to it.
	isTargetAdjacent := func(p Position) bool {
		if p == b {
			return true
		}
		dx := abs(p.X - b.X)
		dy := abs(p.Y - b.Y)
		return dx+dy == 1
	}

	// Already in the target zone – no move needed.
	if isTargetAdjacent(a) {
		return a, false
	}

	// Build a set of allowed tile types for fast lookup.
	allowed := make(map[TileType]bool)
	for _, t := range allowedTypes {
		allowed[t] = true
	}

	// BFS node.
	type node struct {
		pos    Position
		parent *node
	}

	startNode := &node{pos: a}
	queue := []*node{startNode}

	visited := make([][]bool, MapRows)
	for i := range visited {
		visited[i] = make([]bool, MapCols)
	}
	visited[a.Y][a.X] = true

	// Iterate over the provided direction offsets.
	for len(queue) > 0 {
		curr := queue[0]
		queue = queue[1:]

		for _, d := range dirPattern {
			nx, ny := curr.pos.X+d.X, curr.pos.Y+d.Y
			// Bounds check.
			if nx < 0 || ny < 0 || nx >= MapCols || ny >= MapRows {
				continue
			}
			nextPos := Position{X: nx, Y: ny}

			// Skip if already visited or tile type is not allowed.
			if visited[ny][nx] || !allowed[mp[ny][nx].TileType] {
				continue
			}

			newNode := &node{pos: nextPos, parent: curr}

			// If this new position lands in the target zone, reconstruct the first step.
			if isTargetAdjacent(nextPos) {
				step := newNode
				// Walk back to the child of the start node.
				for step.parent != nil && step.parent.pos != a {
					step = step.parent
				}
				return step.pos, true
			}

			visited[ny][nx] = true
			queue = append(queue, newNode)
		}
	}

	return Position{}, false
}
