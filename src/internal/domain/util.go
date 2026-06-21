package domain

import (
	"math"
	"math/rand/v2"
)

func abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}

// get random int value in full range (min, max)
func get_random_in_range(min, max int) int {
	if max <= min {
		return min
	}
	return rand.IntN(max-min+1) + min
}

// euclidean distance between 2 position on the Map
func CalcEuclideanDist(a, b Position) float64 {
	dx := float64(a.X - b.X)
	dy := float64(a.Y - b.Y)
	return math.Sqrt(dx*dx + dy*dy)
}

// Calculate manhattan distance between 2 position on the Map
func CalcManhattanDist(a Position, b Position) int {
	deltaX := abs(a.X - b.X)
	deltaY := abs(a.Y - b.Y)
	return deltaX + deltaY
}

func CalcManhattanDist3D(a Position, b Position, az int, bz int) int {
	deltaX := abs(a.X - b.X)
	deltaY := abs(a.Y - b.Y)
	deltaZ := abs(az - bz)
	return deltaX + deltaY + deltaZ
}
