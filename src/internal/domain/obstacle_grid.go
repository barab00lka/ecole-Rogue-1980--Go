package domain

import (
	"fmt"
)

/*
Obstacle grid with non negative weights. More weight means less chance to choose cell
*/
const (
	cellObstacle ObstacleWeight = 10000 // true obstacle, cannot be used in path
	cellAvoid    ObstacleWeight = 10
	cellCommon                  = 5
	cellPriority                = 0
)

type ObstacleWeight int

// obstacles grid structure. Enemies and generate tunnels have different obstacles
type ObstaclesGrid struct {
	Rows  int
	Cols  int
	_grid [][]ObstacleWeight
}

func NewGrid(rows, cols int) *ObstaclesGrid {
	_grid := make([][]ObstacleWeight, rows)
	for i := range _grid {
		_grid[i] = make([]ObstacleWeight, cols)
		for j := range _grid[i] {
			_grid[i][j] = cellCommon
		}
	}

	return &ObstaclesGrid{Rows: rows, Cols: cols, _grid: _grid}
}

func (g *ObstaclesGrid) Get(pos Position) ObstacleWeight {
	return g._grid[pos.Y][pos.X]
}

func (g *ObstaclesGrid) Set(pos Position, value ObstacleWeight) {
	if pos.X >= 0 && pos.X < g.Cols && pos.Y >= 0 && pos.Y < g.Rows {
		g._grid[pos.Y][pos.X] = value
	}
}

func (g *ObstaclesGrid) SetMany(pos []Position, value ObstacleWeight) {
	for _, p := range pos {
		g.Set(p, value)
	}
}

func (g *ObstaclesGrid) SetManyObstacles(pos []Position) {
	for _, p := range pos {
		g.Set(p, cellObstacle)
	}
}

func (g *ObstaclesGrid) SetManyPriority(pos []Position) {
	for _, p := range pos {
		g.Set(p, cellPriority)
	}
}

func (g *ObstaclesGrid) SetPriority(pos Position) {
	g.Set(pos, cellPriority)
}

func (g *ObstaclesGrid) SetObstacle(pos Position) {
	g.Set(pos, cellObstacle)
}

func (g *ObstaclesGrid) SetManyAvoid(pos []Position) {
	g.SetMany(pos, cellAvoid)
}

func (g *ObstaclesGrid) IsObstacle(pos Position) bool {
	return g.Get(pos) == cellObstacle
}

const (
	RedGradient0 = "\x1b[38;2;255;0;0m"     // Pure red
	RedGradient1 = "\x1b[38;2;255;43;43m"   // Dark-red
	RedGradient2 = "\x1b[38;2;255;85;85m"   // Medium-red
	RedGradient3 = "\x1b[38;2;255;128;128m" // Light-red
	RedGradient4 = "\x1b[38;2;255;170;170m" // Very light-red
	RedGradient5 = "\x1b[38;2;255;213;213m" // Almost white
	RedGradient6 = "\x1b[38;2;255;255;255m" // White

	// Reset after use
	Reset = "\x1b[0m"
)

func (g *ObstaclesGrid) Print() {
	printcolor := func(color string) {
		fmt.Printf("%s█%s", color, Reset)
	}
	for i := 0; i < g.Rows; i++ {
		for j := 0; j < g.Cols; j++ {
			switch g.Get(Position{X: j, Y: i}) {
			case cellObstacle:
				printcolor(RedGradient0)
			case cellAvoid:
				printcolor(RedGradient2)
			case cellCommon:
				printcolor(RedGradient4)
			case cellPriority:
				printcolor(RedGradient6)
			}
		}
		fmt.Println()
	}
	fmt.Println()
}
