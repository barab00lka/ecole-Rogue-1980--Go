// src/internal/domain/inventory_test.go
package domain

import (
	"testing"
)

func TestInventory_Add_Remove(t *testing.T) {
	inv := NewInventory()

	// Add a regular item
	item1 := Item{Entity: Entity{ID: 1}, Type: ItemWeapon, Attributes: Attributes{}}
	if !inv.Add(&item1) {
		t.Error("Expected Add to succeed for item1")
	}
	if inv.Size() != 1 {
		t.Errorf("Expected size 1, got %d", inv.Size())
	}
	if inv.Items[1] == nil {
		t.Error("Expected item1 to be in Items")
	}
	if inv.CountersByType[ItemWeapon] != 1 {
		t.Errorf("Expected counter for weapon to be 1, got %d", inv.CountersByType[ItemWeapon])
	}
	if item1.InventoryID != 1 {
		t.Errorf("Expected item1.InventoryID to be 1, got %d", item1.InventoryID)
	}

	// Try adding same item again (should fail - already in inventory)
	if inv.Add(&item1) {
		t.Error("Expected Add to fail for item already in inventory")
	}
	if inv.Size() != 1 {
		t.Errorf("Expected size still 1, got %d", inv.Size())
	}

	// Try removing non-existent item
	_, ok := inv.Remove(invalidInventoryID)
	if ok {
		t.Error("Expected Remove to fail for non-existent item")
	}

	// Remove existing item
	_, ok = inv.Remove(item1.InventoryID)
	if !ok {
		t.Error("Expected Remove to succeed for item1")
	}
	if inv.Size() != 0 {
		t.Errorf("Expected size 0, got %d", inv.Size())
	}
	if inv.CountersByType[ItemWeapon] != 0 {
		t.Errorf("Expected counter for weapon to be 0, got %d", inv.CountersByType[ItemWeapon])
	}
	if item1.InventoryID != 0 {
		t.Errorf("Expected item1.InventoryID to be 0 after removal, got %d", item1.InventoryID)
	}
}

func TestInventory_Add_Treasure(t *testing.T) {
	inv := NewInventory()

	// Add treasure
	treasure := Item{Entity: Entity{ID: 100}, Type: ItemTreasure, Attributes: Attributes{Value: 5}}
	if !inv.Add(&treasure) {
		t.Error("Expected Add to succeed for treasure")
	}
	// Treasure value is stored in CountersByType[itemTreasure]
	if inv.CountersByType[ItemTreasure] != 5 {
		t.Errorf("Expected counter for treasure to be 5, got %d", inv.CountersByType[ItemTreasure])
	}
	// Treasure doesn't affect inventory size
	if inv.Size() != 0 {
		t.Errorf("Expected size 0 for treasure, got %d", inv.Size())
	}

	// Add more treasure
	treasure2 := Item{Entity: Entity{ID: 101}, Type: ItemTreasure, Attributes: Attributes{Value: 3}}
	if !inv.Add(&treasure2) {
		t.Error("Expected Add to succeed for second treasure")
	}
	// Total should be 5 + 3 = 8
	if inv.CountersByType[ItemTreasure] != 8 {
		t.Errorf("Expected counter for treasure to be 8, got %d", inv.CountersByType[ItemTreasure])
	}
}

func TestInventory_Add_Limit(t *testing.T) {
	inv := NewInventory()

	// Fill inventory up to limit (inventorySizeByType = 9 per type)
	for i := 1; i <= inventorySizeByType; i++ {
		item := Item{Entity: Entity{ID: ID(i)}, Type: ItemWeapon, Attributes: Attributes{}}
		if !inv.Add(&item) {
			t.Errorf("Expected Add to succeed for item %d", i)
		}
	}

	// Try adding one more of same type (should fail - limit reached)
	extra := Item{Entity: Entity{ID: 10}, Type: ItemWeapon, Attributes: Attributes{}}
	if inv.Add(&extra) {
		t.Error("Expected Add to fail when inventory type limit is reached")
	}

	// Adding different type should work
	potion := Item{Entity: Entity{ID: 11}, Type: ItemPotion, Attributes: Attributes{}}
	if !inv.Add(&potion) {
		t.Error("Expected Add to succeed for different item type")
	}
}

func TestInventory_Equip_Unequip_Weapon(t *testing.T) {
	inv := NewInventory()

	// Add weapon
	weapon := Item{Entity: Entity{ID: 20}, Type: ItemWeapon, Attributes: Attributes{}}
	if !inv.Add(&weapon) {
		t.Error("Expected Add to succeed for weapon")
	}
	weaponID := weapon.InventoryID

	// Equip it
	if !inv.EquipWeapon(&weapon) {
		t.Error("Expected EquipWeapon to succeed")
	}
	if inv.equippedWeaponIdx != weaponID {
		t.Errorf("Expected equippedWeaponIdx to be %d, got %d", weaponID, inv.equippedWeaponIdx)
	}
	// Weapon stays in inventory after equipping
	if inv.Size() != 1 {
		t.Errorf("Expected size 1 after equipping, got %d", inv.Size())
	}
	if inv.Items[weaponID] == nil {
		t.Error("Expected weapon to stay in Items after equipping")
	}

	// Try equipping non-inventory item (InventoryID = 0)
	otherWeapon := Item{Entity: Entity{ID: 30}, Type: ItemWeapon, Attributes: Attributes{}, InventoryID: 0}
	if inv.EquipWeapon(&otherWeapon) {
		t.Error("Expected EquipWeapon to fail for non-inventory item")
	}

	if !inv.UnequipWeapon(weaponID) {
		t.Error("Expected UnequipWeapon to succeed")
	}
	if inv.equippedWeaponIdx != invalidInventoryID {
		t.Errorf("Expected equippedWeaponIdx to be reset after unequip, got %d", inv.equippedWeaponIdx)
	}

	// Unequip wrong item (should fail)

	if inv.UnequipWeapon(99) {
		t.Error("Expected UnequipWeapon to fail for wrong item")
	}
}

func TestInventory_Equip_Weapon_Invalid(t *testing.T) {
	inv := NewInventory()

	// Try equipping non-weapon item
	armor := Item{Entity: Entity{ID: 50}, Type: ItemArmor, Attributes: Attributes{}}
	if inv.EquipWeapon(&armor) {
		t.Error("Expected EquipWeapon to fail for non-weapon item")
	}

	// Try equipping item with invalid InventoryID (0)
	weapon := Item{Entity: Entity{ID: 51}, Type: ItemWeapon, Attributes: Attributes{}, InventoryID: 0}
	if inv.EquipWeapon(&weapon) {
		t.Error("Expected EquipWeapon to fail for item with InventoryID 0")
	}
}

func TestInventory_Empty(t *testing.T) {
	inv := NewInventory()
	if inv.Size() != 0 {
		t.Errorf("Expected empty inventory size 0, got %d", inv.Size())
	}
	// Remove on empty inventory should return false
	_, ok := inv.Remove(21)
	if ok {
		t.Error("Expected Remove to return false for empty inventory")
	}
	// Equip on empty inventory should return false (no InventoryID)
	if inv.EquipWeapon(&Item{Entity: Entity{ID: 2}}) {
		t.Error("Expected EquipWeapon to return false for item not in inventory")
	}
}

func TestInventory_Size(t *testing.T) {
	inv := NewInventory()

	// Empty inventory
	if inv.Size() != 0 {
		t.Errorf("Expected empty inventory size 0, got %d", inv.Size())
	}

	// Add items
	item1 := Item{Entity: Entity{ID: 1}, Type: ItemWeapon, Attributes: Attributes{}}
	item2 := Item{Entity: Entity{ID: 2}, Type: ItemPotion, Attributes: Attributes{}}
	item3 := Item{Entity: Entity{ID: 3}, Type: ItemWeapon, Attributes: Attributes{}}

	inv.Add(&item1)
	inv.Add(&item2)
	inv.Add(&item3)

	if inv.Size() != 3 {
		t.Errorf("Expected inventory size 3, got %d", inv.Size())
	}

	// Remove one item
	inv.Remove(item1.InventoryID)
	if inv.Size() != 2 {
		t.Errorf("Expected inventory size 2 after removal, got %d", inv.Size())
	}

	// Add treasure - should not affect size
	treasure := Item{Entity: Entity{ID: 100}, Type: ItemTreasure, Attributes: Attributes{Value: 5}}
	inv.Add(&treasure)
	if inv.Size() != 2 {
		t.Errorf("Expected inventory size 2 after adding treasure, got %d", inv.Size())
	}
}

func TestInventory_Add_ToFullInventory(t *testing.T) {
	inv := NewInventory()

	// Fill weapon slots to limit
	for i := range inventorySizeByType {
		item := Item{Entity: Entity{ID: ID(i + 1)}, Type: ItemWeapon, Attributes: Attributes{}}
		if !inv.Add(&item) {
			t.Errorf("Expected to add weapon %d", i)
		}
	}

	// Try adding another weapon - should fail
	weapon := Item{Entity: Entity{ID: 100}, Type: ItemWeapon, Attributes: Attributes{}}
	if inv.Add(&weapon) {
		t.Error("Expected adding weapon to full type slot to fail")
	}

	// Should be able to add different types
	armor := Item{Entity: Entity{ID: 200}, Type: ItemArmor, Attributes: Attributes{}}
	if !inv.Add(&armor) {
		t.Error("Expected adding armor to succeed")
	}

	potion := Item{Entity: Entity{ID: 300}, Type: ItemPotion, Attributes: Attributes{}}
	if !inv.Add(&potion) {
		t.Error("Expected adding potion to succeed")
	}
}

func TestInventory_Use(t *testing.T) {
	inv := NewInventory()

	food := Item{Entity: Entity{ID: 1}, Type: ItemFood, Attributes: Attributes{Health: 10}}
	if !inv.Add(&food) {
		t.Fatal("Expected Add to succeed for food")
	}
	if !inv.Use(food.InventoryID) {
		t.Fatal("Expected Use to succeed for food")
	}
	if inv.Size() != 0 {
		t.Fatalf("Expected food to be removed after use, got size %d", inv.Size())
	}
	if food.InventoryID != invalidInventoryID {
		t.Fatalf("Expected food InventoryID to be reset, got %d", food.InventoryID)
	}

	weapon := Item{Entity: Entity{ID: 2}, Type: ItemWeapon, Attributes: Attributes{Strength: 5}}
	if !inv.Add(&weapon) {
		t.Fatal("Expected Add to succeed for weapon")
	}
	if !inv.Use(weapon.InventoryID) {
		t.Fatal("Expected Use to equip weapon")
	}
	if !inv.IsWeaponEquipped(weapon.InventoryID) {
		t.Fatal("Expected weapon to be equipped")
	}
	if !inv.Use(weapon.InventoryID) {
		t.Fatal("Expected Use to unequip weapon")
	}
	if inv.IsWeaponEquipped(weapon.InventoryID) {
		t.Fatal("Expected weapon to be unequipped")
	}
}

func TestInventory_GetListOfItemsType(t *testing.T) {
	inv := NewInventory()
	weapon := Item{Entity: Entity{ID: 1}, Type: ItemWeapon, Name: "Sword"}
	food := Item{Entity: Entity{ID: 2}, Type: ItemFood, Name: "Meal"}
	potion := Item{Entity: Entity{ID: 3}, Type: ItemPotion, Name: "Elixir"}

	inv.Add(&weapon)
	inv.Add(&food)
	inv.Add(&potion)

	foodItems := inv.GetListOfItemsType(ItemFood)
	if len(foodItems) != 1 || foodItems[0] != &food {
		t.Fatalf("Expected food list to contain only food, got %#v", foodItems)
	}

	if got := inv.GetListOfItemsType(ItemRedKey); got != nil {
		t.Fatalf("Expected unsupported item type to return nil, got %#v", got)
	}
}

func TestInventory_ListItems(t *testing.T) {
	inv := NewInventory()
	weapon := Item{Entity: Entity{ID: 1}, Type: ItemWeapon, Name: "Sword"}
	food := Item{Entity: Entity{ID: 2}, Type: ItemFood, Name: "Meal"}

	inv.Add(&weapon)
	inv.Add(&food)

	items := inv.ListItems()
	if len(items) != 2 {
		t.Fatalf("Expected 2 items, got %d", len(items))
	}
	if items[0] != &weapon || items[1] != &food {
		t.Fatalf("Expected list to follow inventory slot order, got %#v", items)
	}
}

func TestPlayer_UseWeaponDoesNotStackStrength(t *testing.T) {
	player := CreatePlayerDefaults()
	first := Item{Entity: Entity{ID: 1}, Type: ItemWeapon, Name: "Dagger", Attributes: Attributes{Strength: 5}}
	second := Item{Entity: Entity{ID: 2}, Type: ItemWeapon, Name: "Axe", Attributes: Attributes{Strength: 9}}

	if !player.Inventory.Add(&first) || !player.Inventory.Add(&second) {
		t.Fatal("Expected weapons to be added")
	}

	if !player.UseItem(first.InventoryID) {
		t.Fatal("Expected first weapon to be equipped")
	}
	if player.Strength != DefaultStrength+first.Strength {
		t.Fatalf("Expected first weapon bonus, got strength %d", player.Strength)
	}

	if !player.UseItem(second.InventoryID) {
		t.Fatal("Expected second weapon to be equipped")
	}
	if player.Strength != DefaultStrength+second.Strength {
		t.Fatalf("Expected second weapon to replace first bonus, got strength %d", player.Strength)
	}

	if !player.UseItem(second.InventoryID) {
		t.Fatal("Expected second weapon to be unequipped")
	}
	if player.Strength != DefaultStrength {
		t.Fatalf("Expected strength to return to default, got %d", player.Strength)
	}
}

func TestPlayer_DropEquippedWeaponRemovesBonus(t *testing.T) {
	player := CreatePlayerDefaults()
	weapon := Item{Entity: Entity{ID: 1}, Type: ItemWeapon, Name: "Mace", Attributes: Attributes{Strength: 5}}

	if !player.Inventory.Add(&weapon) {
		t.Fatal("Expected weapon to be added")
	}
	if !player.UseItem(weapon.InventoryID) {
		t.Fatal("Expected weapon to be equipped")
	}
	if !player.DropItem(&weapon) {
		t.Fatal("Expected weapon to be dropped")
	}
	if player.Strength != DefaultStrength {
		t.Fatalf("Expected strength to return to default, got %d", player.Strength)
	}
	if player.Inventory.Size() != 0 {
		t.Fatalf("Expected inventory to be empty, got size %d", player.Inventory.Size())
	}
}
