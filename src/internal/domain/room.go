package domain

import "fmt"

func (r *Room) GetPositions() []Position {
	positions := []Position{}
	for row := r.Rect.Min.Y; row <= r.Rect.Max.Y; row++ {
		for col := r.Rect.Min.X; col <= r.Rect.Max.X; col++ {
			positions = append(positions, Position{X: col, Y: row})
		}
	}

	return positions
}

func (r *Room) Reveal() {
	r.SetVisibility(true)
	for _, d := range r.Doors {
		d.SetVisibility(true)
	}
}

func (r *Room) GetPorchCell(d *Door) (Position, error) {
	for _, n := range d.Position.Get4DNeighbors() {
		if !r.Rect.contains(n, true) {
			return n, nil
		}
	}

	return Position{}, fmt.Errorf("no porch cell")
}

func (r *Room) GetPorches() []Position {
	porches := make([]Position, 0, len(r.Doors))
	for _, door := range r.Doors {
		if p, err := r.GetPorchCell(door); err == nil {
			porches = append(porches, p)
		}
	}

	return porches
}
