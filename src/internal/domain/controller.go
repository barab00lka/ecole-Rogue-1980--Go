package domain

import "fmt"

func (g *Game) CheckGameOver() bool {
	over := true
	switch {
	case !g.Player.IsAlive():
		g.SendMsg(fmt.Sprintf("Game over! You died. Level reached: %d", g.LevelID+1))
	case g.LevelID == LevelMax:
		g.SendMsg(fmt.Sprintf("Game over! You beat level %d", LevelMax))
	default:
		over = false
	}
	return over
}

func (game *Game) GenerateLevel() {
	game.Map = Map{}
	// Spawn all rooms, tunnels, doors all in advance
	game.GenerateDungeon()
	/* Place Monsters, Player and Treasures in Rooms */
	game.Monsters = []*Monster{}
	N := len(game.Rooms)
	startRoomIdx := get_random_in_range(0, N-1) // pick any room as root
	// Pick 1more random room to place Exit into
	offset := get_random_in_range(0, N-2)                        // random offset from startRoomIdx
	exitRoomIdx := (startRoomIdx + 1 + offset) % len(game.Rooms) // +1 to always skip startRoomIdx
	for i, room := range game.Rooms {                            // Populate all rooms witg game objects
		if i == startRoomIdx {
			// place player inside random room
			game.Player.Position = room.Rect.GetRandInside()
			// Make this Room and its Doors visible
			room.Reveal()
		} else {
			if i == exitRoomIdx {
				game.Exit.Position = room.Rect.GetCenter() // not a random position
				game.Exit.SetVisibility(false)

			}

			/* spawn monsters in each room with probability (increases by 5% for each level)
			chance can be more than 100% in that case more than 1 monster can spawn in a single room */
			spawnChance := 0.05*float32(1+game.LevelID) + InitialMonsterSpawnChance
			game.SpawnMonstersWithChance(room, spawnChance)
		}
	}
	game.UpdateMapVisibility()
}

func (g *Game) RoomsAreReacheable() bool {
	// just check tunnels in each room
	notConnected := []*Room{}
	for _, r := range g.Rooms {
		hasTunnel := false
		for _, d := range r.Doors {
			if len(d.Tunnels) > 0 {
				hasTunnel = true
				break
			}
		}
		if !hasTunnel {
			notConnected = append(notConnected, r)
		}
	}
	return len(notConnected) == 0
}

func (g *Game) NewObstaclesGridFromTileMap() *ObstaclesGrid {
	o := NewGrid(MapRows, MapCols)
	for y := range MapRows {
		for x := range MapCols {
			pos := Position{X: x, Y: y}
			if !g.Player.CanMoveTo(pos, &g.Map) {
				o.SetObstacle(pos)
			}
		}
	}

	return o
}

func (g *Game) RoomsAreConnected() bool {
	o := NewGrid(MapRows, MapCols)
	startRoom := g.Rooms[0]
	for _, r := range g.Rooms[1:] {
		if len(Find(startRoom.Rect.GetCenter(), r.Rect.GetCenter(), o, 0)) == 0 {
			return false
		}
	}

	return true
}

func (g *Game) GenerateDungeon() {
	const genAttempts = 10
	genCounter := 0
	for genCounter < genAttempts {
		g.Rooms = g.GenerateRooms()
		g.Doors = g.GenerateDoors()
		g.Tunnels = g.GenerateTunnels()

		if g.RoomsAreReacheable() && g.RoomsAreConnected() {
			break
		}

		genCounter++
	}

	if genCounter < genAttempts {
		g.Items = g.GenerateItems(g.LevelID)
	} else {
		panic("Failed to generate dungeon")
	}
}

func (g *Game) ControlMonsters() {
	for _, m := range g.Monsters {
		// Check health and drop treasure if monster died
		if !m.IsAlive() {
			g.Statistics.DefeatedEnemies++
			g.Player.XP += m.XP
			// TODO <- Drop treasure on m.Position
			g.RemoveMonster(m)
			continue
		}

		// Toggle random invisibility for ghost
		if m.Type == Ghost && !m.Fighting && !m.Chasing {
			m.Invisible = get_random_in_range(0, 1) == 1
		}

		distance := float64(CalcManhattanDist(m.Position, g.Player.Position))
		if distance <= m.Hostility {
			m.Chasing = true
		}
		if m.Chasing {
			// Dont move if already withing Fighting distance to player
			if distance <= 1 {
				m.Fighting = true
				m.Invisible = false
				m.Visible = true
				if m.Attack(&g.Player) {
					g.Statistics.TotalHitsReceived++
					g.SendMsg(fmt.Sprintf("You got hit by the %s", m.Type.String()))
				} else {
					g.SendMsg(fmt.Sprintf("The %s misses you", m.Type.String()))
				}
				continue
			} else {
				m.Fighting = false
			}

			move, pathFound := m.MoveTowards(g.Player.Position, &g.Map) // try to find path  for chase
			m.Chasing = pathFound                                       // if path was not found, will not chase
			if move != (Position{}) {                                   // move will be 0,0 if no path found, so we check for that
				if monster, occupied := g.GetMonsterAtPosition(move); !occupied && monster != m {
					m.Position = move
				}
			}
		}

		if !m.Chasing && m.Type != Mimic {
			// Random move within room
			for _, r := range g.Rooms { // locate monster in a room
				// TODO <- переделать RandomMove(InRoom) так, чтобы не передавать туда Room аргументом
				if r.Rect.contains(m.Position, false) {
					move := m.RandomMoveInRoom(r)
					if monster, occupied := g.GetMonsterAtPosition(move); m.CanMoveTo(move, &g.Map) && (!occupied || monster == m) {
						m.Position = move
					}

					break // found monster in this room, so break
				}
			}
		}
	}
}

func (s *Game) RemoveMonster(dead *Monster) {
	for i, m := range s.Monsters {
		if m == dead {
			s.Monsters = append(s.Monsters[:i], s.Monsters[i+1:]...)
			s.SendMsg(fmt.Sprintf("You defeated the %s!", m.Type.String()))
			return
		}
	}
}

func (g *Game) IsBarrier(game *Game, x, y int, dir Position) bool {
	newPos := Position{
		g.Player.X + dir.X,
		g.Player.Y + dir.Y,
	}
	if newPos.X < 0 || newPos.Y < 0 || newPos.X >= MapCols || newPos.Y >= MapRows {
		return true
	}
	if !g.Noclip && !g.Player.CanMoveTo(newPos, &g.Map) {
		return true
	}
	return false
}

func (g *Game) ControlPlayer(dir Position) {
	newPos := Position{
		g.Player.X + dir.X,
		g.Player.Y + dir.Y,
	}

	if g.IsBarrier(g, g.Player.X, g.Player.Y, dir) {
		return
	}

	m, isAttack := g.GetMonsterAtPosition(newPos)
	switch {
	case g.Player.Sleep:
		g.SendMsg("You were put to sleep for 1 turn. Not doing anything..")
		g.Player.Sleep = false
		return
	case isAttack:
		if g.Player.Attack(m) {
			g.SendMsg(fmt.Sprintf("You hit the %s!", m.Type.String()))
		} else {
			g.SendMsg(fmt.Sprintf("You swing and miss the %s!", m.Type.String()))
		}
		g.Statistics.TotalHitsDealt++
	default:
		g.Player.Position = newPos // Change player position
		g.Statistics.TilesTraveled++
		if item, ok := g.GetItemAtPosition(newPos); ok {
			collected := g.Player.CollectItem(item)
			if collected {
				delete(g.Items, newPos) // remove item from map after collecting
				g.SendMsg(fmt.Sprintf("You pick up %s.", item.String()))
				if item.Type == ItemTreasure {
					g.Statistics.TotalTreasureCollected++
				}
			}
		}
	}

	g.Player.Debuf()
	g.Player.TurnsAlive++
	g.UpdateMapVisibility()
}

func (g *Game) UseItem(idx int) bool {
	item, ok := g.Player.Inventory.Get(idx)
	if !ok {
		return false
	}
	if !g.Player.UseItem(idx) {
		return false
	}

	switch item.Type {
	case ItemFood:
		g.Statistics.FoodConsumed++
	case ItemPotion:
		g.Statistics.ElixirsDrunk++
	case ItemScroll:
		g.Statistics.ScrollsRead++
	}

	return true
}

func (g *Game) DropItem(idx int) bool {
	item, ok := g.Player.Inventory.Get(idx)
	if ok && g.Player.DropItem(item) {
		item.Position = g.Player.Position
		g.Items[item.Position] = item
		return true
	}

	return false
}

func (g *Game) ListPotions() []*Item {
	return g.Player.Inventory.GetListOfItemsType(ItemPotion)
}
func (g *Game) ListWeapons() []*Item {
	return g.Player.Inventory.GetListOfItemsType(ItemWeapon)
}
func (g *Game) ListFood() []*Item {
	return g.Player.Inventory.GetListOfItemsType(ItemFood)
}
func (g *Game) ListScrolls() []*Item {
	return g.Player.Inventory.GetListOfItemsType(ItemScroll)
}
