package domain

import (
	"slices"
	"testing"
)

// Helper function to create an obstacles grid
func createObstacles(rows, cols int, blocked []Position) *ObstaclesGrid {
	obstacles := NewGrid(rows, cols)
	obstacles.SetManyObstacles(blocked)

	return obstacles
}

// Helper function to check if path contains a position
func pathContains(path []Position, pos Position) bool {
	return slices.Contains(path, pos)
}

// TestAStar_SimplePath tests basic path finding
func TestAStar_SimplePath(t *testing.T) {
	obstacles := createObstacles(10, 10, []Position{})
	start := Position{X: 0, Y: 0}
	end := Position{X: 5, Y: 5}

	path := AStar(start, end, obstacles, DIAGONAL_DIRECTIONS)

	if path == nil {
		t.Fatal("Expected a path, got nil")
	}

	// Path should start at start and end at end
	if path[0] != start {
		t.Errorf("Path should start at %v, got %v", start, path[0])
	}
	if path[len(path)-1] != end {
		t.Errorf("Path should end at %v, got %v", end, path[len(path)-1])
	}
}

// TestAStar_DirectPath tests horizontal movement
func TestAStar_DirectPath(t *testing.T) {
	obstacles := createObstacles(10, 10, []Position{})
	start := Position{X: 0, Y: 0}
	end := Position{X: 8, Y: 0}

	path := AStar(start, end, obstacles, DIAGONAL_DIRECTIONS)

	if path == nil {
		t.Fatal("Expected a path, got nil")
	}

	// Path should start at start and end at end
	if path[0] != start {
		t.Errorf("Path should start at %v, got %v", start, path[0])
	}
	if path[len(path)-1] != end {
		t.Errorf("Path should end at %v, got %v", end, path[len(path)-1])
	}
}

// TestAStar_DiagonalMovement tests diagonal path finding
func TestAStar_DiagonalMovement(t *testing.T) {
	obstacles := createObstacles(10, 10, []Position{})
	start := Position{X: 0, Y: 0}
	end := Position{X: 3, Y: 3}

	path := AStar(start, end, obstacles, DIAGONAL_DIRECTIONS)

	if path == nil {
		t.Fatal("Expected a path, got nil")
	}

	// Path should start at start and end at end
	if path[0] != start {
		t.Errorf("Path should start at %v, got %v", start, path[0])
	}
	if path[len(path)-1] != end {
		t.Errorf("Path should end at %v, got %v", end, path[len(path)-1])
	}
}

// TestAStar_WithObstacles tests path finding around obstacles
func TestAStar_WithObstacles(t *testing.T) {
	blocked := []Position{{X: 1, Y: 0}, {X: 1, Y: 1}, {X: 1, Y: 2}}
	obstacles := createObstacles(10, 10, blocked)
	start := Position{X: 0, Y: 0}
	end := Position{X: 2, Y: 2}

	path := AStar(start, end, obstacles, DIAGONAL_DIRECTIONS)

	if path == nil {
		t.Fatal("Expected a path, got nil")
	}

	// Path should avoid obstacles
	for _, pos := range blocked {
		if pathContains(path, pos) {
			t.Errorf("Path should not contain obstacle at %v", pos)
		}
	}
}

// TestAStar_BlockingPath tests when path is blocked
func TestAStar_BlockingPath(t *testing.T) {
	blocked := []Position{{X: 1, Y: 0}, {X: 1, Y: 1}, {X: 1, Y: 2}, {X: 1, Y: 3}, {X: 1, Y: 4}}
	obstacles := createObstacles(10, 10, blocked)
	start := Position{X: 0, Y: 0}
	end := Position{X: 5, Y: 0}

	path := AStar(start, end, obstacles, DIAGONAL_DIRECTIONS)

	if path == nil {
		// Expected when path is completely blocked
		return
	}

	// If path exists, it should avoid obstacles
	for _, pos := range blocked {
		if pathContains(path, pos) {
			t.Errorf("Path should not contain obstacle at %v", pos)
		}
	}
}

// TestAStar_StartBlocked tests when start position is blocked
func TestAStar_StartBlocked(t *testing.T) {
	blocked := []Position{{X: 0, Y: 0}}
	obstacles := createObstacles(10, 10, blocked)
	start := Position{X: 0, Y: 0}
	end := Position{X: 5, Y: 5}

	path := AStar(start, end, obstacles, DIAGONAL_DIRECTIONS)

	if path != nil {
		t.Errorf("Expected nil when start is blocked, got path: %v", path)
	}
}

// TestAStar_EndBlocked tests when end position is blocked
func TestAStar_EndBlocked(t *testing.T) {
	blocked := []Position{{X: 5, Y: 5}}
	obstacles := createObstacles(10, 10, blocked)
	start := Position{X: 0, Y: 0}
	end := Position{X: 5, Y: 5}

	path := AStar(start, end, obstacles, DIAGONAL_DIRECTIONS)

	if path != nil {
		t.Errorf("Expected nil when end is blocked, got path: %v", path)
	}
}

// TestAStar_StartEqualsEnd tests when start equals end
func TestAStar_StartEqualsEnd(t *testing.T) {
	obstacles := createObstacles(10, 10, []Position{})
	start := Position{X: 3, Y: 3}
	end := Position{X: 3, Y: 3}

	path := AStar(start, end, obstacles, DIAGONAL_DIRECTIONS)

	if path == nil {
		t.Fatal("Expected a path (single position), got nil")
	}

	if len(path) != 1 {
		t.Errorf("Expected single position path, got %d positions", len(path))
	}

	if path[0] != start {
		t.Errorf("Expected path to contain only start position %v, got %v", start, path[0])
	}
}

// TestAStar_NoPath tests when no path is possible
func TestAStar_NoPath(t *testing.T) {
	blocked := []Position{
		{X: 1, Y: 0}, {X: 1, Y: 1}, {X: 1, Y: 2}, {X: 1, Y: 3}, {X: 1, Y: 4},
		{X: 2, Y: 0}, {X: 2, Y: 1}, {X: 2, Y: 2}, {X: 2, Y: 3}, {X: 2, Y: 4},
		{X: 3, Y: 0}, {X: 3, Y: 1}, {X: 3, Y: 2}, {X: 3, Y: 3}, {X: 3, Y: 4},
		{X: 4, Y: 0}, {X: 4, Y: 1}, {X: 4, Y: 2}, {X: 4, Y: 3}, {X: 4, Y: 4},
	}
	obstacles := createObstacles(10, 10, blocked)
	start := Position{X: 0, Y: 0}
	end := Position{X: 5, Y: 5}

	path := AStar(start, end, obstacles, DIAGONAL_DIRECTIONS)

	if path != nil {
		t.Errorf("Expected nil when no path is possible, got path: %v", path)
	}
}

// TestAStar_LargeGrid tests path finding on a larger grid
func TestAStar_LargeGrid(t *testing.T) {
	obstacles := createObstacles(100, 100, []Position{})
	start := Position{X: 0, Y: 0}
	end := Position{X: 50, Y: 50}

	path := AStar(start, end, obstacles, DIAGONAL_DIRECTIONS)

	if path == nil {
		t.Fatal("Expected a path, got nil")
	}

	if path[0] != start {
		t.Errorf("Path should start at %v, got %v", start, path[0])
	}
	if path[len(path)-1] != end {
		t.Errorf("Path should end at %v, got %v", end, path[len(path)-1])
	}
}

// TestAStar_WithDiagonalObstacles tests path finding around diagonal obstacles
func TestAStar_WithDiagonalObstacles(t *testing.T) {
	blocked := []Position{
		{X: 1, Y: 0}, {X: 2, Y: 0},
		{X: 0, Y: 1}, {X: 1, Y: 1}, {X: 2, Y: 1}, {X: 3, Y: 1},
		{X: 0, Y: 2}, {X: 1, Y: 2}, {X: 2, Y: 2}, {X: 3, Y: 2},
		{X: 0, Y: 3}, {X: 1, Y: 3}, {X: 2, Y: 3}, {X: 3, Y: 3},
		{X: 1, Y: 4}, {X: 2, Y: 4}, {X: 1, Y: 5},
	}
	obstacles := createObstacles(10, 10, blocked)
	start := Position{X: 0, Y: 0}
	end := Position{X: 4, Y: 5}

	path := AStar(start, end, obstacles, DIAGONAL_DIRECTIONS)

	if path == nil {
		t.Fatal("Expected a path, got nil")
	}

	// Path should avoid obstacles
	for _, pos := range blocked {
		if pathContains(path, pos) {
			t.Errorf("Path should not contain obstacle at %v", pos)
		}
	}
}

// TestAStar_BorderObstacles tests path finding with border obstacles
func TestAStar_BorderObstacles(t *testing.T) {
	blocked := []Position{
		{X: 0, Y: 0}, {X: 1, Y: 0}, {X: 2, Y: 0},
		{X: 0, Y: 1}, {X: 2, Y: 1},
		{X: 0, Y: 2}, {X: 1, Y: 2}, {X: 2, Y: 2},
	}
	obstacles := createObstacles(10, 10, blocked)
	start := Position{X: 3, Y: 0}
	end := Position{X: 3, Y: 2}

	path := AStar(start, end, obstacles, DIAGONAL_DIRECTIONS)

	if path == nil {
		t.Fatal("Expected a path, got nil")
	}

	// Path should avoid obstacles
	for _, pos := range blocked {
		if pathContains(path, pos) {
			t.Errorf("Path should not contain obstacle at %v", pos)
		}
	}
}

// TestAStar_NegativeBounds tests out of bounds start position
func TestAStar_NegativeBounds(t *testing.T) {
	obstacles := createObstacles(10, 10, []Position{})
	start := Position{X: -1, Y: 0}
	end := Position{X: 5, Y: 5}

	path := AStar(start, end, obstacles, DIAGONAL_DIRECTIONS)

	if path != nil {
		t.Errorf("Expected nil for out of bounds start, got path: %v", path)
	}
}

// TestAStar_OverflowBounds tests out of bounds end position
func TestAStar_OverflowBounds(t *testing.T) {
	obstacles := createObstacles(10, 10, []Position{})
	start := Position{X: 0, Y: 0}
	end := Position{X: 15, Y: 5}

	path := AStar(start, end, obstacles, DIAGONAL_DIRECTIONS)

	if path != nil {
		t.Errorf("Expected nil for out of bounds end, got path: %v", path)
	}
}

// TestAStar_EmptyObstacles tests with empty obstacles array
func TestAStar_EmptyObstacles(t *testing.T) {
	obstacles := NewGrid(0, 0)

	start := Position{X: 0, Y: 0}
	end := Position{X: 5, Y: 5}

	path := AStar(start, end, obstacles, DIAGONAL_DIRECTIONS)

	if path != nil {
		t.Errorf("Expected nil for empty obstacles, got path: %v", path)
	}
}

// TestAStar_ZeroRowObstacles tests with zero rows
func TestAStar_ZeroRowObstacles(t *testing.T) {
	obstacles := NewGrid(0, 0)

	start := Position{X: 0, Y: 0}
	end := Position{X: 5, Y: 5}

	path := AStar(start, end, obstacles, DIAGONAL_DIRECTIONS)

	if path != nil {
		t.Errorf("Expected nil for zero rows, got path: %v", path)
	}
}

// TestAStar_ZeroColObstacles tests with zero columns
func TestAStar_ZeroColObstacles(t *testing.T) {
	obstacles := NewGrid(1, 0)

	start := Position{X: 0, Y: 0}
	end := Position{X: 5, Y: 5}

	path := AStar(start, end, obstacles, DIAGONAL_DIRECTIONS)

	if path != nil {
		t.Errorf("Expected nil for zero columns, got path: %v", path)
	}
}

// TestAStar_SingleCell tests with 1x1 grid
func TestAStar_SingleCell(t *testing.T) {
	obstacles := createObstacles(1, 1, []Position{})
	start := Position{X: 0, Y: 0}
	end := Position{X: 0, Y: 0}

	path := AStar(start, end, obstacles, DIAGONAL_DIRECTIONS)

	if path == nil {
		t.Fatal("Expected a path for single cell, got nil")
	}

	if len(path) != 1 {
		t.Errorf("Expected single position path, got %d positions", len(path))
	}
}

// TestAStar_SingleCellBlocked tests with 1x1 grid where start/end is blocked
func TestAStar_SingleCellBlocked(t *testing.T) {
	blocked := []Position{{X: 0, Y: 0}}
	obstacles := createObstacles(1, 1, blocked)
	start := Position{X: 0, Y: 0}
	end := Position{X: 0, Y: 0}

	path := AStar(start, end, obstacles, DIAGONAL_DIRECTIONS)

	if path != nil {
		t.Errorf("Expected nil for blocked single cell, got path: %v", path)
	}
}

// TestAStar_LongPath tests a longer path
func TestAStar_LongPath(t *testing.T) {
	blocked := []Position{}
	obstacles := createObstacles(20, 20, blocked)
	start := Position{X: 0, Y: 0}
	end := Position{X: 15, Y: 15}

	path := AStar(start, end, obstacles, DIAGONAL_DIRECTIONS)

	if path == nil {
		t.Fatal("Expected a path, got nil")
	}

	if path[0] != start {
		t.Errorf("Path should start at %v, got %v", start, path[0])
	}
	if path[len(path)-1] != end {
		t.Errorf("Path should end at %v, got %v", end, path[len(path)-1])
	}

	// Path length should be reasonable (at most diagonal distance)
	expectedMin := abs(end.X-start.X) + abs(end.Y-start.Y)
	if len(path) > expectedMin+1 {
		t.Errorf("Path too long: %d steps for Manhattan distance %d", len(path), expectedMin)
	}
}

// TestAStar_MultipleObstacles tests with many obstacles
func TestAStar_MultipleObstacles(t *testing.T) {
	blocked := []Position{}
	for x := range 10 {
		for y := range 10 {
			if x != y && x != y+1 && x != y-1 {
				blocked = append(blocked, Position{X: x, Y: y})
			}
		}
	}
	obstacles := createObstacles(10, 10, blocked)
	start := Position{X: 0, Y: 0}
	end := Position{X: 5, Y: 5}

	path := AStar(start, end, obstacles, DIAGONAL_DIRECTIONS)

	if path == nil {
		t.Fatal("Expected a path, got nil")
	}

	// Path should avoid obstacles
	for _, pos := range blocked {
		if pathContains(path, pos) {
			t.Errorf("Path should not contain obstacle at %v", pos)
		}
	}
}

// TestAStar_CornerToCorner tests path from corner to corner
func TestAStar_CornerToCorner(t *testing.T) {
	blocked := []Position{}
	obstacles := createObstacles(10, 10, blocked)
	start := Position{X: 0, Y: 0}
	end := Position{X: 9, Y: 9}

	path := AStar(start, end, obstacles, DIAGONAL_DIRECTIONS)

	if path == nil {
		t.Fatal("Expected a path, got nil")
	}

	if path[0] != start {
		t.Errorf("Path should start at %v, got %v", start, path[0])
	}
	if path[len(path)-1] != end {
		t.Errorf("Path should end at %v, got %v", end, path[len(path)-1])
	}
}

// TestAStar_ZigzagPattern tests path finding with zigzag obstacles
func TestAStar_ZigzagPattern(t *testing.T) {
	blocked := []Position{}
	for y := range 10 {
		if y%2 == 0 {
			blocked = append(blocked, Position{X: 5, Y: y})
		} else {
			blocked = append(blocked, Position{X: 4, Y: y})
		}
	}
	obstacles := createObstacles(10, 10, blocked)
	start := Position{X: 0, Y: 0}
	end := Position{X: 9, Y: 9}

	path := AStar(start, end, obstacles, DIAGONAL_DIRECTIONS)

	if path == nil {
		t.Fatal("Expected a path, got nil")
	}

	// Path should avoid obstacles
	for _, pos := range blocked {
		if pathContains(path, pos) {
			t.Errorf("Path should not contain obstacle at %v", pos)
		}
	}
}

// TestAStar_SpiralPattern tests path finding with spiral obstacles
func TestAStar_SpiralPattern(t *testing.T) {
	blocked := []Position{}
	for x := range 10 {
		for y := range 10 {
			if x == 0 || x == 9 || y == 0 || y == 9 {
				if !(x >= 2 && x <= 7 && y >= 2 && y <= 7) {
					blocked = append(blocked, Position{X: x, Y: y})
				}
			}
		}
	}
	obstacles := createObstacles(10, 10, blocked)
	start := Position{X: 2, Y: 2}
	end := Position{X: 7, Y: 7}

	path := AStar(start, end, obstacles, DIAGONAL_DIRECTIONS)

	if path == nil {
		t.Fatal("Expected a path, got nil")
	}

	// Path should avoid obstacles
	for _, pos := range blocked {
		if pathContains(path, pos) {
			t.Errorf("Path should not contain obstacle at %v", pos)
		}
	}
}
