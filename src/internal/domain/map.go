package domain

import "fmt"

func (m *Map) SetTile(pos Position, t TileType, visible bool) {
	m[pos.Y][pos.X].TileType = t
	m[pos.Y][pos.X].Visibility.Visible = visible
}

func (m *Map) PrintTiles() {
	for y := range MapRows {
		for x := range MapCols {
			fmt.Print(m[y][x].TileType)
		}
		fmt.Println()
	}
	fmt.Println()
}

func (g *Game) PrintObjectsMap() {
	type CellType rune

	const (
		PLAYER   = 'P'
		MONSTER  = 'M'
		TREASURE = 'T'
		DOOR     = 'D'
		EXIT     = 'E'
		TUNNEL   = 'T'
		SPACE    = ' '
		ROOM     = 'R'
	)

	var cells [MapRows][MapCols]rune
	for _, room := range g.Rooms {
		for _, p := range room.GetPositions() {
			cells[p.Y][p.X] = ROOM
		}
	}

	for _, t := range g.Tunnels {
		for _, p := range t.Path {
			cells[p.Y][p.X] = TUNNEL
		}
	}

	for _, d := range g.Doors {
		cells[d.Position.Y][d.Position.X] = DOOR
	}

	for y := range MapRows {
		for x := range MapCols {
			if cells[y][x] == rune(0) {
				fmt.Print(" ")
				continue
			}
			fmt.Print(string(cells[y][x]))
		}
		fmt.Println()
	}
	fmt.Println()
}

func (t TileType) String() string {
	names := map[TileType]string{
		TileWall:               "Wall",
		TileFloor:              "Floor",
		TileStairs:             "Stairs(Exit)",
		TileDoor:               "Door",
		TileDoorClosedNoLock:   "DoorClosed",
		TileDoorClosedRedLock:  "DoorClosedR",
		TileDoorClosedBlueLock: "DoorClosedB",
		TileDoorClosedGoldLock: "DoorClosedG",
		TileDoorOpened:         "Open Door",
		TileTunnelSpace:        "Tunnel",
		TilePlayer:             "PlayerTIle",
		TileTreasure:           "Treasure",
		TileZombie:             "Zombietile",
		TileOgre:               "OgreTile",
		TileVampire:            "VampTile",
		TileGhost:              "GhostTile",
		TileSnakeMage:          "SnakeTile",
	}
	if name, ok := names[t]; ok {
		return name
	}
	return fmt.Sprintf("Unknown(%d)", int(t))
}
