package domain

import "math/rand/v2"

const (
	genItemTries             = 5
	potionDurationMultiplier = 10
)

// GenerateItems generates a list of items based on the level, only for map items, monster items are generated separately
func (g *Game) GenerateItems(level int) map[Position]*Item {
	items := make(map[Position]*Item)

	for _, r := range g.Rooms {
		itemNum := rand.IntN(3) + 1 // 2-3 items per room
		for range itemNum {
			item := GenerateRandomItem(level)

			tries := 0
			for tries < genItemTries {
				item.Position = r.Rect.GetRandInside()
				if !g.IsMonsterAtPosition(item.Position) && !g.IsItemAtPosition(item.Position) && !g.IsExit(item.Position) {
					break
				}

				tries++
			}

			if tries != genItemTries {
				items[item.Position] = &item
			}
		}
	}

	return items
}

// GenerateRandomItem creates a random item based on the level
// Higher levels have a chance to generate stronger items
func GenerateRandomItem(level int) Item {
	if level <= 0 {
		level = 1
	}

	// Determine item type based on weights (can be adjusted)
	itemType := getRandomItemType()

	// Generate base attributes
	name := getItemName(itemType, level)

	// Calculate bonus based on level
	bonus := calculateBonus(level, itemType.GetModifier())

	var item Item
	switch itemType {
	case ItemFood:
		item = Item{
			Type: itemType,
			Name: name,
			Attributes: Attributes{
				Health: int(bonus), // food restores health
			},
		}
	case ItemPotion:
		item = Item{
			Type: itemType,
			Name: name,
			Attributes: Attributes{
				Strength:  int(bonus),
				Dexterity: int(bonus),
				MaxHealth: int(bonus),
				Turns:     int(bonus) * potionDurationMultiplier,
				//HP:        int(bonus),
			},
		}
	case ItemWeapon:
		item = Item{
			Type: itemType,
			Name: name,
			Attributes: Attributes{
				Strength: int(bonus * 2), // weapons boost damage
			},
		}
	case ItemArmor:
		item = Item{
			Type: itemType,
			Name: name,
			Attributes: Attributes{
				Health: int(bonus * 5), // armor increases max health
			},
		}
	case ItemRing:
		item = Item{
			Type: itemType,
			Name: name,
			Attributes: Attributes{
				Dexterity: int(bonus * 2), // rings boost agility
			},
		}
	case ItemScroll:
		item = Item{
			Type: itemType,
			Name: name,
			Attributes: Attributes{
				MaxHealth: int(bonus * 5),
				Dexterity: int(bonus * 2),
				Strength:  int(bonus * 2),
			},
		}
	}

	return item
}

// calculateBonus calculates the attribute bonus based on level
// Higher levels get larger bonuses
func calculateBonus(level int, mod itemModifier) int {
	// Base bonus is level, with some randomness
	// Level 1: 1-3 bonus
	// Level 5: 5-15 bonus
	// Level 10: 10-30 bonus
	minBonus := level
	maxBonus := max(level*int(mod), minBonus)

	return rand.IntN(maxBonus-minBonus+1) + minBonus
}

// getRandomItemType returns a random item type based on rarity weights
func getRandomItemType() ItemType {
	// Weights: food (40%), potion (20%), weapon (15%), armor (15%), ring (7%), scroll (3%)
	roll := rand.IntN(100)

	switch {
	case roll < 40:
		return ItemFood
	case roll < 60:
		return ItemPotion
	case roll < 75:
		return ItemWeapon
	// case roll < 90:
	// 	return itemArmor
	// case roll < 97:
	// 	return itemRing
	default:
		return ItemScroll
	}
}

// getItemName generates a descriptive name for the item based on type and level
func getItemName(itemType ItemType, level int) string {
	prefix := getPrefix(level)
	baseName := getBaseName(itemType)

	if prefix == "" {
		return baseName
	}
	return prefix + " " + baseName
}

// getPrefix returns a quality prefix based on level
func getPrefix(level int) string {
	if level < 6 {
		return getRandomString([]string{"Weak", "Cheap", "Simple"})
	} else if level < 9 {
		return getRandomString([]string{"Average", "Standard", "Normal", "Good"})
	} else if level < 12 {
		return getRandomString([]string{"Strong", "Powerful", "Effective", "Robust"})
	} else if level < 15 {
		return getRandomString([]string{"Powerful", "Exceptional", "Superior"})
	} else if level < 18 {
		return getRandomString([]string{"Exceptional", "Legendary", "Epic"})
	} else {
		return getRandomString([]string{"Legendary", "Mythical", "Godlike", "Ultimate"})
	}
}

// getBaseName returns the base name for an item type
func getBaseName(itemType ItemType) string {
	switch itemType {
	case ItemFood:
		return getRandomString([]string{"Food", "Meal", "Rations", "Snack", "Banquet"})
	case ItemPotion:
		return getRandomString([]string{"Potion", "Elixir", "Draught", "Brew"})
	case ItemWeapon:
		return getRandomString([]string{"Weapon", "Sword", "Axe", "Mace", "Dagger", "Club"})
	// case itemArmor:
	// 	return getRandomString([]string{"Armor", "Shield", "Plate", "Mail", "Guard"})
	// case itemRing:
	// 	return getRandomString([]string{"Ring", "Band", "Amulet", "Orb"})
	case ItemScroll:
		return getRandomString([]string{"Scroll", "Tome", "Book", "Manuscript", "Parchment"})
	default:
		return "Item"
	}
}

// getRandomString returns a random string from the slice
func getRandomString(strings []string) string {
	if len(strings) == 0 {
		return ""
	}
	return strings[rand.IntN(len(strings))]
}

// GenerateRandomLoot creates multiple random items for loot drops
func GenerateRandomLoot(level int, count int) []Item {
	items := make([]Item, 0, count)

	for range count {
		items = append(items, GenerateRandomItem(level))
	}

	return items
}
