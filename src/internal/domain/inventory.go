package domain

const (
	inventorySizeByType = 9
	totalInventorySize  = int(ItemInventoryTypesNum) * inventorySizeByType
	invalidInventoryID  = 0
)

type Inventory struct {
	Items             [totalInventorySize + 1]*Item // idx start from 1
	CountersByType    [ItemTotalNum]int
	equippedWeaponIdx int
}

func NewInventory() *Inventory {
	return &Inventory{}
}

func (s *Inventory) AddTreasure(item *Item) bool {
	if item.Type == ItemTreasure {
		s.CountersByType[ItemTreasure] += int(item.Attributes.Value)
		return true
	}

	return false
}

func (s *Inventory) Treasure() int {
	return s.CountersByType[ItemTreasure]
}

func (s *Inventory) _isValidInventoryID(id int) bool {
	return id > invalidInventoryID && id <= totalInventorySize
}

/*
EquipWeapon returns true if item was equipped. Could be equipped only from inventory
*/
func (s *Inventory) EquipWeapon(item *Item) bool {
	if item.Type != ItemWeapon || item.InventoryID == invalidInventoryID {
		return false
	}

	s.equippedWeaponIdx = item.InventoryID
	return true
}

func (s *Inventory) UnequipWeapon(idx int) bool {
	if !s._isValidInventoryID(idx) || s.equippedWeaponIdx != idx {
		return false
	}

	s.equippedWeaponIdx = invalidInventoryID
	return true
}

// Add returns true if item was added to inventory
func (s *Inventory) Add(item *Item) bool {
	switch item.Type {
	case ItemTreasure:
		s.AddTreasure(item)
		return true
	default:
		if item.InventoryID != invalidInventoryID || s.CountersByType[item.Type] >= inventorySizeByType {
			return false
		}
		for id := invalidInventoryID + 1; id <= totalInventorySize; id++ {
			if s.Items[id] == nil {
				s.Items[id] = item
				item.InventoryID = id
				s.CountersByType[item.Type]++
				return true
			}
		}
	}

	return false
}

func (s *Inventory) Get(idx int) (*Item, bool) {
	if s._isValidInventoryID(idx) {
		if s.Items[idx] != nil {
			return s.Items[idx], true
		}
	}

	return nil, false
}

func (s *Inventory) Remove(idx int) (*Item, bool) {
	if !s._isValidInventoryID(idx) || s.Items[idx] == nil {
		return nil, false
	}

	item := s.Items[idx]
	s.Items[idx] = nil
	if s.equippedWeaponIdx == idx {
		s.equippedWeaponIdx = invalidInventoryID
	}
	s.CountersByType[item.Type]--
	item.InventoryID = invalidInventoryID
	return item, true
}

func (s *Inventory) Size() int {
	size := 0
	for id := invalidInventoryID + 1; id <= totalInventorySize; id++ {
		if s.Items[id] != nil {
			size++
		}
	}
	return size
}

func (s *Inventory) Use(idx int) bool {
	if !s._isValidInventoryID(idx) || s.Items[idx] == nil {
		return false
	}

	switch s.Items[idx].Type {
	case ItemWeapon:
		if s.Items[idx].InventoryID == s.equippedWeaponIdx {
			return s.UnequipWeapon(idx)
		}
		return s.EquipWeapon(s.Items[idx])

	default:
		_, _ = s.Remove(idx)
		return true
	}
}

func (s *Inventory) IsWeaponEquipped(idx int) bool {
	return idx != invalidInventoryID && s.equippedWeaponIdx == idx
}

func (i *Inventory) ListItems() []*Item {
	var list []*Item
	for id := invalidInventoryID + 1; id <= totalInventorySize; id++ {
		if i.Items[id] != nil {
			list = append(list, i.Items[id])
		}
	}

	return list
}

func (i *Inventory) GetListOfItemsType(t ItemType) []*Item {
	var list []*Item
	for _, it := range i.ListItems() {
		if it.Type == t {
			list = append(list, it)
		}
	}

	return list
}
