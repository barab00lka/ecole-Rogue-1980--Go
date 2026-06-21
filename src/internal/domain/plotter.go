package domain

/* Plot methods put static Entities on the Game.Map and update other movable Entities' Visibility. Plot methods are called in UpdateMap method at the end of the gamestate.

The Map can be used to track objects or entities but the Map is always a snapshot of the PREVIOUS game state, so its better to track objects positions by their Position field, when doing game logic.
The Map will later be captured in View and rendered */

// this is called last after all objects are updated
func (g *Game) UpdateMap(nextFloor bool) {
	// g.Map = [MapRows][MapCols]Tile{} // fills tiles with Space (0)
	if nextFloor {
		g.LevelID++
		g.Statistics.DeepestLevelReached = g.LevelID
		g.GenerateLevel()
	}
	g.PlotRooms()
	g.PlotItems()
	g.PlotDoors()
	g.PlotTunnels()
	g.PlotExit()

	if g.Nofog {
		g.SetAllVisible()
	} else {
		g.UpdateMapVisibility()
	}

}

func (g *Game) UpdateMapVisibility() {
	playerPos := g.Player.Position

	g.Player.DiscoverTilesAround(&g.Map)
	for _, t := range g.Tunnels {
		if t.contains(playerPos) {
			for _, m := range g.Monsters {
				m.SetVisibility(t.contains(m.Position))
			}
		}
	}

	playerOnDoor := g.Map[playerPos.Y][playerPos.X].TileType == TileDoor
	for _, r := range g.Rooms {
		if playerOnDoor && r.Rect.contains(playerPos, true) {
			g.Map.FOV(playerPos, &r.Rect) // this sets Visible only to tiles that are in player's FOV
			r.Discovered = true
		}
	}
	// Set visibility for all Rooms and remember which one contains the player
	var visibleRoom *Room
	for _, r := range g.Rooms {
		visible := r.Rect.contains(playerPos, false)
		r.SetVisibility(visible)
		if visible {
			visibleRoom = r
		}
	}

	// Set visibility for Entities
	g.Exit.SetVisibility(visibleRoom != nil && visibleRoom.Rect.contains(g.Exit.Position, false))
	for _, m := range g.Monsters {
		m.SetVisibility(g.Map[m.Position.Y][m.Position.X].Visible && !m.Invisible)
	}
	for _, item := range g.Items {
		item.SetVisibility(visibleRoom != nil && visibleRoom.Rect.contains(item.Position, false))
	}

}

func (g *Game) SetAllVisible() {
	for y := range MapRows {
		for x := range MapCols {
			g.Map[y][x].Visibility.Visible = true
			if m, ok := g.GetMonsterAtPosition(Position{X: x, Y: y}); ok {
				m.Visible = true
			}
		}
	}
}

func (g *Game) PlotItems() {
	for _, item := range g.Items {
		if item.Tile() != TileSpace { // 0
			g.SetTile(item.Position, item.Tile(), item.Visible)
		}
	}
}

func (g *Game) PlotExit() {
	g.SetTile(g.Exit.Position, TileStairs, g.Exit.Visible)
}

func (g *Game) PlotRooms() {
	for _, room := range g.Rooms {

		startX := room.Rect.Min.X
		startY := room.Rect.Min.Y
		endX := room.Rect.Max.X
		endY := room.Rect.Max.Y

		// Top wall (including corners)
		for x := startX; x <= endX; x++ {
			g.SetTile(Position{X: x, Y: startY}, TileWall, room.Discovered)
		}
		// Bottom wall
		for x := startX; x <= endX; x++ {
			g.SetTile(Position{X: x, Y: endY}, TileWall, room.Discovered)
		}
		// Left and right walls (excluding corners, to avoid double‑draw)
		for y := startY + 1; y < endY; y++ {
			g.SetTile(Position{X: startX, Y: y}, TileWall, room.Discovered)
			g.SetTile(Position{X: endX, Y: y}, TileWall, room.Discovered)
		}
		// Floor (all interior cells)
		for y := startY + 1; y < endY; y++ {
			for x := startX + 1; x < endX; x++ {
				g.SetTile(Position{X: x, Y: y}, TileFloor, room.Visible)
			}
		}
	}
}

func (g *Game) PlotTunnels() {
	for _, t := range g.Tunnels {
		for _, p := range t.Path {
			g.Map[p.Y][p.X].TileType = TileTunnelSpace
		}
	}
}

func (g *Game) PlotDoors() {
	for _, door := range g.Doors {
		g.Map[door.Y][door.X].TileType = TileDoor
	}
}
