package domain

import "slices"

const (
	DefaultHealth    int = 100
	DefaultMaxHealth int = DefaultHealth
	DefaultArmor     int = 0
	DefaultDexterity int = 50
	DefaultStrength  int = 30
)

func CreatePlayerDefaults() Player {
	return Player{
		Unit: Unit{
			FightInfo: FightInfo{},
			Attributes: Attributes{
				Health:    DefaultHealth,
				MaxHealth: DefaultMaxHealth,
				Dexterity: DefaultDexterity,
				Strength:  DefaultStrength,
			},
		},
	}
}

// Returns true if Player is allowed to move to the Tile of Map m by Position p
func (p *Player) CanMoveTo(pos Position, m *Map) bool {
	allowedTileTypes := []TileType{TileFloor, TileGhost, TileOgre, TileVampire,
		TileZombie, TileSnakeMage, TileDoor, TileDoorOpened,
		TileTunnelSpace, TileStairs, TileTreasure, TilePlayer,
		TileWeapon, TilePotion, TileFood, TileScroll,
		TileBlueKey, TileRedKey, TileGoldKey}
	return slices.Contains(allowedTileTypes, m[pos.Y][pos.X].TileType)
}

func (p *Player) DiscoverTilesAround(m *Map) {
	// Player's position
	py := p.Y
	px := p.X

	if m[py][px].TileType != TileTunnelSpace {
		return
	}

	// Loop over a 3x3 area centered on the player
	for dy := -1; dy <= 1; dy++ {
		for dx := -1; dx <= 1; dx++ {
			y := py + dy
			x := px + dx
			// Check bounds
			if y >= 0 && y < MapRows && x >= 0 && x < MapCols {
				m[y][x].SetVisibility(true)
			}
		}
	}
}

func (p *Player) Tile() TileType {
	return TilePlayer
}

// collectItem returns true if item was collected
func (p *Player) CollectItem(item *Item) bool {
	if p.Position != item.Position {
		return false
	}

	return p.Inventory.Add(item)
}

func (p *Player) DropItem(item *Item) bool {
	if item.Type == ItemWeapon && p.Inventory.IsWeaponEquipped(item.InventoryID) {
		p.Attributes.Sub(item.Attributes)
	}

	_, ok := p.Inventory.Remove(item.InventoryID)
	return ok
}

// Deals damage to enemy (reducing its health) and returns true. Returns false if missed attack
func (p *Player) Attack(monster *Monster) bool {
	if dmg, ok := CalculateDamage(&p.Unit, &monster.Unit); ok {
		// Reduce enemy's health
		monster.Health -= int(dmg)
		// Update fight info
		p.FightInfo.DmgDealtTotal += uint(dmg)
		monster.FightInfo.DmgReceivedTotal += uint(dmg)

		return true
	}
	return false

}

func (p *Player) UseItem(idx int) bool {
	item, ok := p.Inventory.Get(idx)
	if !ok {
		return false
	}

	if item.Type == ItemWeapon {
		wasEquipped := p.Inventory.IsWeaponEquipped(item.InventoryID)
		equippedWeapon, hasEquippedWeapon := p.Inventory.Get(p.Inventory.equippedWeaponIdx)
		if success := p.Inventory.Use(item.InventoryID); success {
			if wasEquipped {
				p.Attributes.Sub(item.Attributes)
			} else {
				if hasEquippedWeapon {
					p.Attributes.Sub(equippedWeapon.Attributes)
				}
				p.Attributes.Add(item.Attributes)
			}
			return true
		}
		return false
	}

	if success := p.Inventory.Use(item.InventoryID); success {
		p.Attributes.Add(item.Attributes)
		if p.Health > p.MaxHealth {
			p.Health = p.MaxHealth
		}

		if item.Type == ItemPotion {
			p.Effects = append(p.Effects, Effect{Item: item, startedAt: p.TurnsAlive})
		}
		return true
	}

	return false
}

func (p *Player) ReadScroll(item *Item) bool {
	return true
}

func (p *Player) Debuf() {
	activeEffects := p.Effects[:0]
	for _, e := range p.Effects {
		if p.TurnsAlive-e.startedAt >= e.Item.Turns {
			p.Attributes.Sub(e.Item.Attributes)
			continue
		}

		activeEffects = append(activeEffects, e)
	}
	p.Effects = activeEffects
}
