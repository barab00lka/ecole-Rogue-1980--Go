package domain

// Item is an entity that could be dropped, picked up and mostly equipped
type Item struct {
	Entity
	Attributes
	Type        ItemType
	Name        string
	InventoryID int // starts from 1, 0 means not in inventory
}

type ItemType int

const (
	ItemFood              ItemType = iota // restore hp
	ItemPotion                            // increase stats for n turns
	ItemWeapon                            // increase damage
	ItemScroll                            // increase stats permanently, must be in backpack
	ItemInventoryTypesNum                 // how many types support is implemented in inventory

	ItemArmor // increase armor = % decrease damage
	ItemRing  // increase agility = hit and evasion chance
	// increase stats permanently, must be in backpack
	ItemTreasure
	ItemTotalNum
)

const (
	ItemRedKey ItemType = iota + ItemTotalNum
	ItemBlueKey
	ItemGoldKey
)

type itemModifier int

const (
	foodModifier   = 1
	potionModifier = 1
	weaponModifier = 1
	scrollModifier = 1
)

func NewItem(pos Position) *Item {
	return &Item{Entity: NewEntity(pos)}
}

func (it ItemType) GetModifier() itemModifier {
	switch it {
	case ItemFood:
		return foodModifier
	case ItemPotion:
		return potionModifier
	case ItemWeapon:
		return weaponModifier
	case ItemScroll:
		return scrollModifier
	default:
		return 1
	}
}

func (item *Item) Tile() TileType {
	var t TileType
	switch item.Type {
	case ItemWeapon:
		t = TileWeapon
	case ItemTreasure:
		t = TileTreasure
	case ItemPotion:
		t = TilePotion
	case ItemRedKey:
		t = TileRedKey
	case ItemBlueKey:
		t = TileBlueKey
	case ItemGoldKey:
		t = TileGoldKey
	case ItemScroll:
		t = TileScroll
	case ItemFood:
		t = TileFood
	}
	return t
}

func (i *Item) WithType(itemType ItemType) *Item {
	i.Type = itemType
	return i
}

func (i *Item) WithName(name string) *Item {
	i.Name = name
	return i
}

func (i *Item) WithXP(XP int) *Item {
	i.XP = int(XP)
	return i
}

func (i *Item) String() string {
	return i.Name
}
