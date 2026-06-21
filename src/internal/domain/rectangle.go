package domain

func NewRectangle(min, max Position) Rectangle {
	return Rectangle{Min: min, Max: max}
}

func (rect *Rectangle) GetCorners() []Position {
	return []Position{
		rect.Min,
		rect.Max,
		{X: rect.Min.X, Y: rect.Max.Y},
		{X: rect.Max.X, Y: rect.Min.Y},
	}
}

func (rect *Rectangle) GetTopLeft() Position {
	return rect.Min
}

func (rect *Rectangle) GetBottomRight() Position {
	return rect.Max
}

func (rect *Rectangle) GetTopRight() Position {
	return Position{X: rect.Max.X, Y: rect.Min.Y}
}

func (rect *Rectangle) GetBottomLeft() Position {
	return Position{X: rect.Min.X, Y: rect.Max.Y}
}

func (rect *Rectangle) GetPoints() []Position {
	allcells := make([]Position, 0, (rect.Max.Y-rect.Min.Y)*(rect.Max.X-rect.Min.X))

	for x := rect.Min.X; x <= rect.Max.X; x++ {
		for y := rect.Min.Y; y <= rect.Max.Y; y++ {
			allcells = append(allcells, Position{X: x, Y: y})
		}
	}

	return allcells
}

func (rect *Rectangle) GetEdge(start, end Position) []Position {
	step := 1
	if start.Y > end.Y || start.X > end.X { // reversed
		step = -1
	}
	edge := make([]Position, 0)

	switch {
	case start.X == end.X: // vertical
		for y := start.Y; y != end.Y; y += step {
			edge = append(edge, Position{X: start.X, Y: y})
		}
	case start.Y == end.Y: // horizontal
		for x := start.X; x != end.X; x += step {
			edge = append(edge, Position{X: x, Y: start.Y})
		}
	}

	edge = append(edge, end)
	return edge
}

/*
GetEdges return edges left-bottom-right-top
*/
func (rect *Rectangle) GetEdges() [][]Position {
	edges := make([][]Position, 4) // num of edges
	edges[0] = rect.GetEdge(rect.GetBottomLeft(), rect.Min)
	edges[1] = rect.GetEdge(rect.Max, rect.GetBottomLeft())
	edges[2] = rect.GetEdge(rect.GetTopRight(), rect.Max)
	edges[3] = rect.GetEdge(rect.Min, rect.GetTopRight())

	return edges
}

func (rect *Rectangle) IsCorner(pos Position) bool {
	return pos == rect.Min || pos == rect.Max || pos == rect.GetTopRight() || pos == rect.GetBottomLeft()
}

// contains проверяет, находится ли позиция внутри прямоугольника.
// Если inclusive == true, границы (Min и Max) включаются.
// Если inclusive == false, границы исключаются (закрытый интервал: [Min, Max] ).
func (rect *Rectangle) contains(pos Position, inclusive bool) bool {
	if inclusive {
		return pos.X >= rect.Min.X && pos.X <= rect.Max.X &&
			pos.Y >= rect.Min.Y && pos.Y <= rect.Max.Y
	} else {
		return pos.X > rect.Min.X && pos.X < rect.Max.X &&
			pos.Y > rect.Min.Y && pos.Y < rect.Max.Y
	}
}

// approximate center of the rectangle, no precision required
func (r *Rectangle) GetCenter() Position {
	return Position{X: (r.Min.X + r.Max.X) / 2, Y: (r.Min.Y + r.Max.Y) / 2}
}

// returns random point inside Rectangle (edges excluded)
func (rect *Rectangle) GetRandInside() Position {
	randInRoom := Position{
		get_random_in_range(1+rect.Min.X, rect.Max.X-1),
		get_random_in_range(1+rect.Min.Y, rect.Max.Y-1),
	}
	return randInRoom
}

func (rect *Rectangle) Resize(step int) Rectangle {
	return NewRectangle(rect.Min.AddX(-step).AddY(-step), rect.Max.AddX(step).AddY(step))
}
