package domain

// Makes tiles visible by calculating bresenham lines from p Position to edges of r Rectangle
func (m *Map) FOV(p Position, r *Rectangle) {
	// room edges opposite from p
	var lines [][]Position

	if i := (Position{p.X, p.Y + 1}); r.contains(i, false) {
		lines = append(lines, drawLineV(i, r.GetBottomLeft()), drawLineV(i, r.GetBottomRight()))
	} else if i := (Position{p.X, p.Y - 1}); r.contains(i, false) {
		lines = append(lines, drawLineV(i, r.GetTopLeft()), drawLineV(i, r.GetTopRight()))
	} else if i := (Position{p.X + 1, p.Y}); r.contains(i, false) {
		lines = append(lines, drawLineH(i, r.GetTopRight()), drawLineH(i, r.GetBottomRight()))
	} else if i := (Position{p.X - 1, p.Y}); r.contains(i, false) {
		lines = append(lines, drawLineH(i, r.GetTopLeft()), drawLineH(i, r.GetBottomLeft()))
	} else {
		return
	}
	if len(lines[0]) != len(lines[1]) {
		panic("incorrect lines generated (length not equal)")
	}

	for i := range len(lines[0]) {
		a, b := lines[0][i], lines[1][i]
		// fill span between a and b
		if a.X == b.X {
			for y := min(a.Y, b.Y); y <= max(a.Y, b.Y); y++ {
				m[y][a.X].Visible = true
			}
		} else {
			for x := min(a.X, b.X); x <= max(a.X, b.X); x++ {
				m[a.Y][x].Visible = true
			}
		}
	}
}

// returns horizontal bresenham line from a to b
func drawLineH(a, b Position) []Position {
	var line []Position
	if a.X > b.X {
		a.X, b.X = b.X, a.X
		a.Y, b.Y = b.Y, a.Y
	}
	dx := b.X - a.X
	dy := b.Y - a.Y
	var dir int
	if dy < 0 {
		dir = -1
	} else {
		dir = 1
	}
	dy *= dir

	if dx != 0 {
		y := a.Y
		p := 2*dy - dx
		for i := range dx + 1 {
			line = append(line, Position{a.X + i, y})

			if p >= 0 {
				y += dir
				p = p - 2*dx
			}
			p = p + 2*dy
		}
	}
	return line
}

// returns vertical bresenham line from a to b
func drawLineV(a, b Position) []Position {
	var line []Position
	if a.Y > b.Y {
		a.X, b.X = b.X, a.X
		a.Y, b.Y = b.Y, a.Y
	}
	dx := b.X - a.X
	dy := b.Y - a.Y
	var dir int
	if dx < 0 {
		dir = -1
	} else {
		dir = 1
	}
	dx *= dir

	if dy != 0 {
		x := a.X
		p := 2*dx - dy
		for i := range dy + 1 {
			line = append(line, Position{x, a.Y + i})

			if p >= 0 {
				x += dir
				p = p - 2*dy
			}
			p = p + 2*dx
		}
	}
	return line
}
