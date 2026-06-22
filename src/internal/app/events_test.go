package app

import (
	"errors"
	"os"
	"path/filepath"
	"rogue/internal/domain"
	"strings"
	"testing"
)

func TestEmptyNameStartsGameWithDefaultName(t *testing.T) {
	session := &GameSession{
		state:   StateStartInput,
		game:    &domain.Game{},
		running: true,
	}
	ev := InputEvent{Type: KeyEnter, Symbol: "\n"}
	session.HandleInput(ev)

	if session.state != StatePlaying {
		t.Fatalf("expected Playing, got %v", session.state)
	}

	if session.game.Player.Name != defaultPlayerName {
		t.Fatalf("expected %q, got %q", defaultPlayerName, session.game.Player.Name)
	}
}

func TestNonEmptyNameStartsGame(t *testing.T) {
	session := &GameSession{
		state:   StateStartInput,
		game:    &domain.Game{},
		running: true,
	}

	session.inputBuffer = "User Name"
	enter := InputEvent{Type: KeyEnter}
	session.HandleInput(enter)

	if session.state != StatePlaying {
		t.Fatalf("expected Playing, got %v", session.state)
	}

	if session.game.Player.Name != "User Name" {
		t.Fatalf("expected %q, got %q", "User Name", session.game.Player.Name)
	}

	if session.inputBuffer != "" {
		t.Fatalf("expected empty input buffer, got %q", session.inputBuffer)
	}
}

func TestEventSymbol(t *testing.T) {
	session := &GameSession{
		state:   StateStartInput,
		game:    &domain.Game{},
		running: true,
	}

	session.inputBuffer = ""
	session.HandleInput(InputEvent{Type: KeyRune, Symbol: "U"})
	session.HandleInput(InputEvent{Type: KeyRune, Symbol: "s"})
	session.HandleInput(InputEvent{Type: KeyRune, Symbol: "e"})
	session.HandleInput(InputEvent{Type: KeyRune, Symbol: "r"})
	session.HandleInput(InputEvent{Type: KeyRune, Symbol: " "})
	session.HandleInput(InputEvent{Type: KeyRune, Symbol: "N"})
	session.HandleInput(InputEvent{Type: KeyRune, Symbol: "a"})
	session.HandleInput(InputEvent{Type: KeyRune, Symbol: "m"})
	session.HandleInput(InputEvent{Type: KeyRune, Symbol: "e"})
	session.HandleInput(InputEvent{Type: KeyEnter})

	if session.game.Player.Name != "User Name" {
		t.Fatalf("expected %q, got %q", "User Name", session.game.Player.Name)
	}

	if session.inputBuffer != "" {
		t.Fatalf("expected empty input buffer, got %q", session.inputBuffer)
	}
}

func TestEventBackspace(t *testing.T) {
	session := &GameSession{
		state:   StateStartInput,
		game:    &domain.Game{},
		running: true,
	}

	session.inputBuffer = ""
	session.HandleInput(InputEvent{Type: KeyBackspace})
	session.HandleInput(InputEvent{Type: KeyBackspace})
	session.HandleInput(InputEvent{Type: KeyRune, Symbol: "U"})
	session.HandleInput(InputEvent{Type: KeyRune, Symbol: "s"})
	session.HandleInput(InputEvent{Type: KeyRune, Symbol: "e"})
	session.HandleInput(InputEvent{Type: KeyRune, Symbol: "r"})
	session.HandleInput(InputEvent{Type: KeyBackspace})
	session.HandleInput(InputEvent{Type: KeyRune, Symbol: "d"})
	session.HandleInput(InputEvent{Type: KeyEnter})

	if session.game.Player.Name != "Used" {
		t.Fatalf("expected %q, got %q", "Used", session.game.Player.Name)
	}

	if session.inputBuffer != "" {
		t.Fatalf("expected empty input buffer, got %q", session.inputBuffer)
	}
}

func TestSaveNoOverwrite(t *testing.T) {
	path := filepath.Join(t.TempDir(), "save")
	savePath := path + ".sav"
	session := &GameSession{
		state:       StateSavePathInput,
		inputBuffer: path,
		game:        &domain.Game{},
		running:     true,
	}
	session.HandleInput(InputEvent{Type: KeyEnter})

	if session.running == true {
		t.Fatalf("expected running is false, got true")
	}
	if _, err := os.Stat(savePath); err != nil {
		t.Fatalf("can't create save %s file: %v", savePath, err)
	}
	if _, err := os.Stat(path); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("save without .sav extension was created")
	}
}

func TestSaveDoesNotDuplicateSavExtension(t *testing.T) {
	path := filepath.Join(t.TempDir(), "save.sav")
	session := &GameSession{
		state:       StateSavePathInput,
		inputBuffer: path,
		game:        &domain.Game{},
		running:     true,
	}
	session.HandleInput(InputEvent{Type: KeyEnter})

	if session.running == true {
		t.Fatalf("expected running is false, got true")
	}
	if _, err := os.Stat(path); err != nil {
		t.Fatalf("can't create save %s file: %v", path, err)
	}
	if _, err := os.Stat(path + ".sav"); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("duplicated .sav extension was created")
	}
}

func TestSaveCancel(t *testing.T) {
	path := filepath.Join(t.TempDir(), "save")
	savePath := path + ".sav"
	session := &GameSession{
		state:       StateSavePathInput,
		inputBuffer: path,
		game:        &domain.Game{},
	}
	session.HandleInput(InputEvent{Type: KeyEscape})

	if session.state != StatePlaying {
		t.Fatalf("expected Playing, got %v", session.state)
	}
	if _, err := os.Stat(savePath); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("file %s created, but save is cancelled", savePath)
	}
}

func TestSaveOverwrite(t *testing.T) {
	path := filepath.Join(t.TempDir(), "save")
	savePath := path + ".sav"
	if err := os.WriteFile(savePath, []byte("old save"), 0644); err != nil {
		t.Fatalf("create test file: %v", err)
	}
	session := &GameSession{
		state:       StateSavePathInput,
		inputBuffer: path,
		game:        &domain.Game{},
		running:     true,
	}
	session.HandleInput(InputEvent{Type: KeyEnter})
	session.HandleInput(InputEvent{Type: KeyYes})

	if session.running == true {
		t.Fatalf("expected running is false, got true")
	}
	if _, err := os.Stat(savePath); err != nil {
		t.Fatalf("can't create save %v file: %v", savePath, err)
	}
}

func TestCancelOverwrite(t *testing.T) {
	path := filepath.Join(t.TempDir(), "save")
	savePath := path + ".sav"
	const original = "old save"
	if err := os.WriteFile(savePath, []byte(original), 0644); err != nil {
		t.Fatalf("create test file: %v", err)
	}
	session := &GameSession{
		state:       StateSavePathInput,
		inputBuffer: path,
		game:        &domain.Game{},
		running:     true,
	}
	session.HandleInput(InputEvent{Type: KeyEnter})
	session.HandleInput(InputEvent{Type: KeyNo})

	if session.state != StatePlaying {
		t.Fatalf("expected Playing, got %v", session.state)
	}
	data, err := os.ReadFile(savePath)
	if err != nil {
		t.Fatalf("read existing save: %v", err)
	}
	if string(data) != original {
		t.Fatalf("save was overwritten after cancellation")
	}
}

func TestSaveErrorDir(t *testing.T) {
	path := filepath.Join(t.TempDir(), "save")
	savePath := path + ".sav"
	if err := os.Mkdir(savePath, 0755); err != nil {
		t.Fatalf("create test directory: %v", err)
	}

	session := &GameSession{
		state:       StateSavePathInput,
		inputBuffer: path,
		game:        &domain.Game{},
		running:     true,
	}

	session.HandleInput(InputEvent{Type: KeyEnter})

	if session.state != StatePlaying {
		t.Fatalf("expected Playing, got %v", session.state)
	}
	if session.currentMessage == "" {
		t.Fatalf("expected save error message")
	}
}

func TestMessageQueueBlocksInputUntilSpace(t *testing.T) {
	queue := domain.NewMsgQueue()
	queue.SendMsg("first message")
	queue.SendMsg("second message")
	session := &GameSession{
		state:   StatePlaying,
		game:    &domain.Game{MessageQueue: queue},
		running: true,
	}

	session.showNextMessageOr(StatePlaying)

	if session.state != StateMessageWait {
		t.Fatalf("expected MessageWait, got %v", session.state)
	}
	if session.currentMessage != "first message" {
		t.Fatalf("expected first message, got %q", session.currentMessage)
	}
	if !session.hasMoreMessages {
		t.Fatalf("expected more messages")
	}

	session.HandleInput(InputEvent{Type: KeyUp})

	if session.currentMessage != "first message" {
		t.Fatalf("expected non-space input to keep current message, got %q", session.currentMessage)
	}

	session.HandleInput(InputEvent{Type: KeyRune, Symbol: " "})

	if session.state != StatePlaying {
		t.Fatalf("expected Playing for final message, got %v", session.state)
	}
	if session.currentMessage != "second message" {
		t.Fatalf("expected second message, got %q", session.currentMessage)
	}
	if session.hasMoreMessages {
		t.Fatalf("expected no more messages after second message")
	}

}

func TestSingleMessageDoesNotBlockInput(t *testing.T) {
	queue := domain.NewMsgQueue()
	queue.SendMsg("only message")
	session := &GameSession{
		state:   StatePlaying,
		game:    &domain.Game{MessageQueue: queue},
		running: true,
	}

	session.showNextMessageOr(StatePlaying)

	if session.state != StatePlaying {
		t.Fatalf("expected Playing, got %v", session.state)
	}
	if session.currentMessage != "only message" {
		t.Fatalf("expected only message, got %q", session.currentMessage)
	}
	if session.hasMoreMessages {
		t.Fatalf("expected no more messages")
	}
}

func TestTerminate(t *testing.T) {
	session := &GameSession{
		state:   StatePlaying,
		game:    &domain.Game{},
		running: true,
	}

	session.HandleInput(InputEvent{Type: KeyTerminate})
	session.HandleInput(InputEvent{Type: KeyYes})

	if session.running == true {
		t.Fatalf("expected running is false, got true")
	}
}

func TestTerminateCancel(t *testing.T) {
	session := &GameSession{
		state:   StatePlaying,
		game:    &domain.Game{},
		running: true,
	}

	session.HandleInput(InputEvent{Type: KeyTerminate})
	session.HandleInput(InputEvent{Type: KeyNo})

	if session.running == false {
		t.Fatalf("expected running is true, got false")
	}

	if session.state != StatePlaying {
		t.Fatalf("expected Playing, got %v", session.state)
	}
}

func TestInventorySelectionUsesDisplayedItem(t *testing.T) {
	player := domain.CreatePlayerDefaults()
	potion := domain.Item{Entity: domain.Entity{ID: 1}, Type: domain.ItemPotion, Name: "Spare Elixir", Attributes: domain.Attributes{Strength: 3}}
	firstFood := domain.Item{Entity: domain.Entity{ID: 2}, Type: domain.ItemFood, Name: "Apple", Attributes: domain.Attributes{Health: 1}}
	secondFood := domain.Item{Entity: domain.Entity{ID: 3}, Type: domain.ItemFood, Name: "Bread", Attributes: domain.Attributes{Health: 7}}

	player.Inventory.Add(&potion)
	player.Inventory.Add(&firstFood)
	player.Inventory.Add(&secondFood)
	secondFoodID := secondFood.InventoryID
	session := &GameSession{
		state:   StatePlaying,
		game:    &domain.Game{Player: player, MessageQueue: domain.NewMsgQueue()},
		running: true,
	}

	session.HandleInput(InputEvent{Type: KeyFood})

	if session.state != StateInventory {
		t.Fatalf("expected Inventory, got %v", session.state)
	}
	if !strings.Contains(session.outputMessage.Text, "1) Apple") || !strings.Contains(session.outputMessage.Text, "2) Bread") {
		t.Fatalf("expected food list, got %q", session.outputMessage.Text)
	}

	session.HandleInput(InputEvent{Type: KeyRune, Symbol: "2"})

	if session.state != StatePlaying {
		t.Fatalf("expected Playing, got %v", session.state)
	}
	if _, ok := session.game.Player.Inventory.Get(secondFoodID); ok {
		t.Fatal("expected selected second food to be consumed")
	}
	if _, ok := session.game.Player.Inventory.Get(firstFood.InventoryID); !ok {
		t.Fatal("expected first food to remain in inventory")
	}
	if session.game.FoodConsumed != 1 {
		t.Fatalf("expected FoodConsumed to be 1, got %d", session.game.FoodConsumed)
	}
	if session.currentMessage != "You eat Bread." {
		t.Fatalf("expected food use message, got %q", session.currentMessage)
	}
}

func TestDropInventoryListShowsStatsAndEquippedWeapon(t *testing.T) {
	player := domain.CreatePlayerDefaults()
	food := domain.Item{Entity: domain.Entity{ID: 1}, Type: domain.ItemFood, Name: "Some food", Attributes: domain.Attributes{Health: 1}}
	scroll := domain.Item{Entity: domain.Entity{ID: 2}, Type: domain.ItemScroll, Name: "A scroll titled 'sehag eus ipbuan arzesri ishso'", Attributes: domain.Attributes{Dexterity: 3, Strength: 3, MaxHealth: 3}}
	weapon := domain.Item{Entity: domain.Entity{ID: 3}, Type: domain.ItemWeapon, Name: "A +1,+1 mace", Attributes: domain.Attributes{Strength: 1}}

	player.Inventory.Add(&food)
	player.Inventory.Add(&scroll)
	player.Inventory.Add(&weapon)
	player.UseItem(weapon.InventoryID)
	session := &GameSession{
		state:   StatePlaying,
		game:    &domain.Game{Player: player, MessageQueue: domain.NewMsgQueue()},
		running: true,
	}

	session.HandleInput(InputEvent{Type: KeyRune, Symbol: "p"})

	expected := "1) Some food +1 HP\n2) A scroll titled 'sehag eus ipbuan arzesri ishso' +3 Dex +3 Str +3 MaxHP\n3) A +1,+1 mace +1 Str (weapon in hand)"
	if session.outputMessage.Text != expected {
		t.Fatalf("expected inventory list with stats:\n%s\ngot:\n%s", expected, session.outputMessage.Text)
	}
}

func TestDropInventoryItemIntoAbyss(t *testing.T) {
	player := domain.CreatePlayerDefaults()
	food := domain.Item{Entity: domain.Entity{ID: 1}, Type: domain.ItemFood, Name: "Some food", Attributes: domain.Attributes{Health: 1}}
	weapon := domain.Item{Entity: domain.Entity{ID: 2}, Type: domain.ItemWeapon, Name: "A +1,+1 mace", Attributes: domain.Attributes{Strength: 1}}

	player.Inventory.Add(&food)
	player.Inventory.Add(&weapon)
	player.UseItem(weapon.InventoryID)
	weaponID := weapon.InventoryID
	session := &GameSession{
		state:   StatePlaying,
		game:    &domain.Game{Player: player, MessageQueue: domain.NewMsgQueue(), Items: make(map[domain.Position]*domain.Item)},
		running: true,
	}

	session.HandleInput(InputEvent{Type: KeyRune, Symbol: "p"})
	session.HandleInput(InputEvent{Type: KeyRune, Symbol: "2"})

	if session.state != StatePlaying {
		t.Fatalf("expected Playing, got %v", session.state)
	}
	if _, ok := session.game.Player.Inventory.Get(weaponID); ok {
		t.Fatal("expected weapon to be dropped from inventory")
	}
	if session.game.Player.Strength != domain.DefaultStrength {
		t.Fatalf("expected equipped weapon bonus to be removed, got strength %d", session.game.Player.Strength)
	}
	if session.currentMessage != "You drop A +1,+1 mace into the abyss." {
		t.Fatalf("expected drop message, got %q", session.currentMessage)
	}
}

func TestWeaponZeroUnequipsCurrentWeapon(t *testing.T) {
	player := domain.CreatePlayerDefaults()
	weapon := domain.Item{Entity: domain.Entity{ID: 1}, Type: domain.ItemWeapon, Name: "A +1,+1 mace", Attributes: domain.Attributes{Strength: 1}}

	player.Inventory.Add(&weapon)
	player.UseItem(weapon.InventoryID)
	session := &GameSession{
		state:   StatePlaying,
		game:    &domain.Game{Player: player, MessageQueue: domain.NewMsgQueue()},
		running: true,
	}

	session.HandleInput(InputEvent{Type: KeyRune, Symbol: "h"})

	expected := "0) Unequip weapon\n1) A +1,+1 mace +1 Str (weapon in hand)"
	if session.outputMessage.Text != expected {
		t.Fatalf("expected weapon inventory list:\n%s\ngot:\n%s", expected, session.outputMessage.Text)
	}

	session.HandleInput(InputEvent{Type: KeyRune, Symbol: "0"})

	if session.game.Player.Strength != domain.DefaultStrength {
		t.Fatalf("expected weapon to be unequipped, got strength %d", session.game.Player.Strength)
	}
	if session.currentMessage != "You unequip A +1,+1 mace." {
		t.Fatalf("expected unequip message, got %q", session.currentMessage)
	}
}
