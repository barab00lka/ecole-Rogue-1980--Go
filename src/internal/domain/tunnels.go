package domain

func NewTunnel(p []Position, start, end *Room) *Tunnel {
	positions := make(map[Position]struct{})
	for _, pos := range p {
		positions[pos] = struct{}{}
	}
	t := &Tunnel{Path: p, startRoom: start, endRoom: end, positions: positions}
	return t
}

func (t *Tunnel) contains(pos Position) bool {
	_, ok := t.positions[pos]

	return ok
}

func (t *Tunnel) Reveal() {
	t.SetVisibility(true)
	for _, d := range t.Doors {
		d.SetVisibility(true)
	}
}
