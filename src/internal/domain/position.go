package domain

import "math"

// Координата клетки на игровом поле
type Position struct {
	X, Y int // координаты в рамках уровня
}

func (p Position) IsNeighbor(other Position) bool {
	return abs(p.X-other.X) <= 1 && abs(p.Y-other.Y) <= 1
}

func (p Position) AddX(x int) Position {
	return Position{X: p.X + x, Y: p.Y}
}

func (p Position) AddY(y int) Position {
	return Position{X: p.X, Y: p.Y + y}
}

func (p Position) Get4DNeighbors() []Position {
	return []Position{p.AddX(1), p.AddY(1), p.AddX(-1), p.AddY(-1)}
}

func (p Position) Sub(another Position) Position {
	return Position{X: p.X - another.X, Y: p.Y - another.Y}
}

func (p Position) DirectionTo(another Position) Position {
	if p.X == another.X && p.Y == another.Y {
		return Stop
	}

	if math.Abs(float64(p.X-another.X)) >= 2 || math.Abs(float64(p.Y-another.Y)) >= 2 {
		return Stop
	}

	dir := another.Sub(p)
	return Position{X: dir.X, Y: dir.Y}
}
