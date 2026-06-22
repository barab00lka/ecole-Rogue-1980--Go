package app

import (
	"fmt"
	"rogue/internal/domain"
	"rogue/internal/storage"
	"strconv"
	"strings"
)

type GameSession struct {
	game  *domain.Game
	state GameState

	currentMessage   string
	hasMoreMessages  bool
	afterMessages    GameState
	outputMessage    Message
	inputBuffer      string
	inventoryItemIDs []int
	inventoryDrop    bool
	inventoryWeapons bool
	rankings         string
	saveFilePath     string
	running          bool
}

type MessageKind int

const (
	MessageNone MessageKind = iota
	MessageSaveOverwrite
	MessageInventoryList
	MessageGameQuit
)

type Message struct {
	Kind MessageKind
	Text string
}

func NewGameSession(cheats Cheats) *GameSession {
	c := domain.Cheats{
		Godmode:  *cheats.GodMode,
		Notarget: *cheats.NoTarget,
		Noclip:   *cheats.NoClip,
		Nofog:    *cheats.NoFog,
		Level:    *cheats.Level,
	}

	game := domain.Game{Cheats: c, LevelID: c.Level}
	game.Player = domain.CreatePlayerDefaults()
	game.GenerateLevel()
	game.MessageQueue = domain.NewMsgQueue()
	game.UpdateMap(false)

	return &GameSession{
		game:         &game,
		saveFilePath: defaultSaveFileName,
		state:        StateStartInput,
		inputBuffer:  "",
		running:      true,
	}
}

func LoadGameSession(path string) (*GameSession, error) {
	data, err := storage.LoadGame(path)
	if err != nil {
		return nil, err
	}

	// data.Game.UpdateMap(false)

	session := &GameSession{
		game:         data,
		saveFilePath: path,
		state:        StatePlaying,
		running:      true,
	}
	if session.game.MessageQueue == nil {
		session.game.MessageQueue = domain.NewMsgQueue()
	}
	return session, nil
}

func (s *GameSession) Running() bool {
	return s.running
}

func (s *GameSession) Save() error {
	return storage.SaveGame(s.saveFilePath, s.game)
}

func (s *GameSession) View() GameView {
	return buildGameView(s)
}

func (s *GameSession) Snapshot() domain.Game {
	return *s.game
}

func (s *GameSession) HandleInput(event InputEvent) {
	if event.Type == KeyRune {
		event.Type = s.runeEvent(event.Symbol)
	}

	switch s.state {
	case StateStartInput:
		s.handleStart(event)
	case StatePlaying:
		s.handlePlaying(event)
	case StateMessageWait:
		s.handleMessageWait(event)
	case StateInventory:
		s.handleInventory(event)
	case StateSavePathInput:
		s.handleSave(event)
	case StateQuestion:
		s.handleQuestion(event)
	case StateGameOver:
		s.handleGameOver(event)
	case StateRankings:
		s.handleRankings(event)
	}
}

func (s *GameSession) handlePlaying(event InputEvent) {
	switch event.Type {
	case KeySkip:
		s.handleMove(domain.Stop)
	case KeyUp:
		s.handleMove(domain.Up)
	case KeyLeft:
		s.handleMove(domain.Left)
	case KeyDown:
		s.handleMove(domain.Down)
	case KeyRight:
		s.handleMove(domain.Right)
	case KeyUpRight:
		s.handleMove(domain.UpRight)
	case KeyUpLeft:
		s.handleMove(domain.UpLeft)
	case KeyDownRight:
		s.handleMove(domain.DownRight)
	case KeyDownLeft:
		s.handleMove(domain.DownLeft)
	case KeyDownStaircase:
		s.handleNextFloor()
	case KeySave:
		s.startSavePathInput()
	case KeyTerminate:
		s.outputMessage = Message{Kind: MessageGameQuit, Text: "Do you wish to end your quest now (Yes/No) ? "}
		s.inputBuffer = ""
		s.state = StateQuestion
	case KeyScrolls, KeyElixirs, KeyFood, KeyWeapons:
		s.openInventory(event.Type, false)
	case KeyDrop:
		s.openInventory(event.Type, true)
	}
}

func (s *GameSession) handleNextFloor() {
	if s.game.Player.Position != s.game.Exit.Position {
		s.game.SendMsg("I see no way down")
		s.showNextMessageOr(StatePlaying)
		return
	}
	s.game.UpdateMap(true)
	s.game.Over = s.game.CheckGameOver()
	nextState := StatePlaying
	if s.game.Over {
		s.recordFinalScore("won")
		nextState = StateGameOver
	}
	s.showNextMessageOr(nextState)
}

func (s *GameSession) handleMove(direction domain.Position) {
	if s.game.IsBarrier(s.game, s.game.Player.X, s.game.Player.Y, direction) {
		return
	}
	s.game.ControlPlayer(direction)
	s.game.ControlMonsters()
	s.game.UpdateMap(false)
	s.game.Over = s.game.CheckGameOver()
	nextState := StatePlaying
	if s.game.Over {
		s.recordFinalScore("killed by a monster")
		nextState = StateGameOver
	}
	s.showNextMessageOr(nextState)
}

func (s *GameSession) handleInventory(event InputEvent) {
	switch event.Type {
	case KeyEscape:
		s.closeInventory()
		return

	case KeyScrolls, KeyElixirs, KeyFood, KeyWeapons:
		s.openInventory(event.Type, false)
	case KeyDrop:
		s.openInventory(event.Type, true)
	case KeyItemID:
		if s.inventoryDrop {
			s.dropInventoryItem(event.Symbol)
			return
		}
		s.useInventoryItem(event.Symbol)
	}
}

func (s *GameSession) openInventory(key InputKey, drop bool) {
	items, emptyMessage := s.inventoryItemsByKey(key, drop)
	if len(items) == 0 {
		s.game.SendMsg(emptyMessage)
		s.showNextMessageOr(StatePlaying)
		return
	}

	s.inventoryItemIDs = s.inventoryItemIDs[:0]
	s.inventoryDrop = drop
	s.inventoryWeapons = !drop && key == KeyWeapons
	var builder strings.Builder
	if s.inventoryWeapons {
		builder.WriteString("0) Unequip weapon\n")
	}
	for idx, item := range items {
		name := itemInventoryLine(item)
		if item.Type == domain.ItemWeapon && s.game.Player.IsWeaponEquipped(item.InventoryID) {
			name = fmt.Sprintf("%s (weapon in hand)", name)
		}
		s.inventoryItemIDs = append(s.inventoryItemIDs, item.InventoryID)
		fmt.Fprintf(&builder, "%d) %s\n", idx+1, name)
	}

	s.outputMessage = Message{Kind: MessageInventoryList, Text: strings.TrimRight(builder.String(), "\n")}
	s.state = StateInventory
}

func itemInventoryLine(item *domain.Item) string {
	parts := []string{item.String()}
	if item.Dexterity != 0 {
		parts = append(parts, fmt.Sprintf("%+d Dex", item.Dexterity))
	}
	if item.Strength != 0 {
		parts = append(parts, fmt.Sprintf("%+d Str", item.Strength))
	}
	if item.Health != 0 {
		parts = append(parts, fmt.Sprintf("%+d HP", item.Health))
	}
	if item.MaxHealth != 0 {
		parts = append(parts, fmt.Sprintf("%+d MaxHP", item.MaxHealth))
	}
	if item.XP != 0 {
		parts = append(parts, fmt.Sprintf("%+d XP", item.XP))
	}
	return strings.Join(parts, " ")
}

func (s *GameSession) inventoryItemsByKey(key InputKey, drop bool) ([]*domain.Item, string) {
	if drop {
		return s.game.Player.Inventory.ListItems(), "Your backpack is empty."
	}

	switch key {
	case KeyScrolls:
		return s.game.ListScrolls(), "You don't have any scrolls."
	case KeyElixirs:
		return s.game.ListPotions(), "You don't have any elixirs."
	case KeyFood:
		return s.game.ListFood(), "You don't have any food."
	case KeyWeapons:
		return s.game.ListWeapons(), "You don't have any weapons."
	default:
		return nil, "Nothing to show."
	}
}

func (s *GameSession) closeInventory() {
	s.inventoryItemIDs = nil
	s.inventoryDrop = false
	s.inventoryWeapons = false
	s.outputMessage = Message{}
	s.state = StatePlaying
}

func (s *GameSession) useInventoryItem(symbol string) {
	if symbol == "0" && s.inventoryWeapons {
		s.unequipCurrentWeapon()
		return
	}

	itemNumber, err := strconv.Atoi(symbol)
	if err != nil || itemNumber < 1 || itemNumber > len(s.inventoryItemIDs) {
		return
	}

	inventoryID := s.inventoryItemIDs[itemNumber-1]
	item, ok := s.game.Player.Inventory.Get(inventoryID)
	if !ok {
		s.closeInventoryAfterMessage("That item is no longer available.")
		return
	}

	itemName := item.String()
	itemType := item.Type
	wasEquipped := s.game.Player.IsWeaponEquipped(inventoryID)
	if !s.game.UseItem(inventoryID) {
		s.closeInventoryAfterMessage(fmt.Sprintf("You can't use %s.", itemName))
		return
	}

	s.finishInventoryTurn(itemUseMessage(itemType, itemName, wasEquipped))
}

func (s *GameSession) unequipCurrentWeapon() {
	for _, item := range s.game.ListWeapons() {
		if s.game.Player.IsWeaponEquipped(item.InventoryID) {
			itemName := item.String()
			if s.game.UseItem(item.InventoryID) {
				s.finishInventoryTurn(fmt.Sprintf("You unequip %s.", itemName))
			}
			return
		}
	}
	s.closeInventoryAfterMessage("You have no weapon in hand.")
}

func (s *GameSession) dropInventoryItem(symbol string) {
	itemNumber, err := strconv.Atoi(symbol)
	if err != nil || itemNumber < 1 || itemNumber > len(s.inventoryItemIDs) {
		return
	}

	inventoryID := s.inventoryItemIDs[itemNumber-1]
	item, ok := s.game.Player.Inventory.Get(inventoryID)
	if !ok {
		s.closeInventoryAfterMessage("That item is no longer available.")
		return
	}

	itemName := item.String()
	if !s.game.DropItem(inventoryID) {
		s.closeInventoryAfterMessage(fmt.Sprintf("You can't drop %s.", itemName))
		return
	}
	s.finishInventoryTurn(fmt.Sprintf("You drop %s into the abyss.", itemName))
}

func (s *GameSession) closeInventoryAfterMessage(message string) {
	s.inventoryItemIDs = nil
	s.inventoryDrop = false
	s.inventoryWeapons = false
	s.outputMessage = Message{}
	s.game.SendMsg(message)
	s.showNextMessageOr(StatePlaying)
}

func (s *GameSession) finishInventoryTurn(message string) {
	s.inventoryItemIDs = nil
	s.inventoryDrop = false
	s.inventoryWeapons = false
	s.outputMessage = Message{}
	s.game.SendMsg(message)
	s.game.ControlMonsters()
	s.game.UpdateMap(false)
	s.game.Over = s.game.CheckGameOver()
	nextState := StatePlaying
	if s.game.Over {
		s.recordFinalScore("killed by a monster")
		nextState = StateGameOver
	}
	s.showNextMessageOr(nextState)
}

func itemUseMessage(itemType domain.ItemType, name string, wasEquipped bool) string {
	switch itemType {
	case domain.ItemFood:
		return fmt.Sprintf("You eat %s.", name)
	case domain.ItemPotion:
		return fmt.Sprintf("You drink %s.", name)
	case domain.ItemScroll:
		return fmt.Sprintf("You read %s.", name)
	case domain.ItemWeapon:
		if wasEquipped {
			return fmt.Sprintf("You unequip %s.", name)
		}
		return fmt.Sprintf("You equip %s.", name)
	default:
		return fmt.Sprintf("You use %s.", name)
	}
}

func (s *GameSession) showNextMessageOr(nextState GameState) {
	s.afterMessages = nextState
	s.showNextMessageIfAny()
}

func (s *GameSession) showNextMessageIfAny() {
	if s.game.MessageQueue == nil {
		s.game.MessageQueue = domain.NewMsgQueue()
	}

	msg, _ := s.game.GetMsg()
	if msg.Note == "" {
		s.currentMessage = ""
		s.hasMoreMessages = false
		s.state = s.afterMessages
		return
	}

	s.currentMessage = msg.Note
	s.hasMoreMessages = s.game.MessageQueue.Len() > 0
	if s.hasMoreMessages {
		s.state = StateMessageWait
		return
	}
	s.state = s.afterMessages
}

func (s *GameSession) showAppMessage(text string, nextState GameState) {
	s.currentMessage = text
	s.hasMoreMessages = false
	s.afterMessages = nextState
	s.state = nextState
}

func (s *GameSession) handleMessageWait(event InputEvent) {
	if event.Type == KeySkip {
		s.showNextMessageIfAny()
	}
}

func (s *GameSession) startSavePathInput() {
	s.inputBuffer = ""
	s.outputMessage = Message{
		Kind: MessageNone,
		Text: fmt.Sprintf("Save file (press enter to default to %q) ? ", defaultSaveFileName),
	}
	s.state = StateSavePathInput
}

func (s *GameSession) processBasicInput(event InputEvent) {
	switch event.Type {
	case KeyRune:
		s.inputBuffer += event.Symbol
	case KeyBackspace:
		symbols := []rune(s.inputBuffer)
		if len(symbols) > 0 {
			s.inputBuffer = string(symbols[:len(symbols)-1])
		}
	}
}

func (s *GameSession) handleStart(event InputEvent) {
	switch event.Type {
	case KeyEnter:
		name := strings.TrimSpace(s.inputBuffer)
		if name == "" {
			name = defaultPlayerName
		}
		s.state = StatePlaying
		s.game.Player.Name = name
		s.inputBuffer = ""
	case KeyTerminate:
		s.running = false
	default:
		s.processBasicInput(event)
	}
}

func (s *GameSession) handleSave(event InputEvent) {
	switch event.Type {
	case KeyEnter:
		if s.inputBuffer != "" {
			s.saveFilePath = normalizeSaveFilePath(s.inputBuffer)
		} else {
			s.saveFilePath = normalizeSaveFilePath(s.saveFilePath)
		}

		exist, isDir, err := storage.CheckFile(s.saveFilePath)
		if isDir {
			s.showAppMessage(fmt.Sprint(s.saveFilePath, " is directory!"), StatePlaying)
			return
		}
		if exist {
			s.outputMessage = Message{Kind: MessageSaveOverwrite, Text: fmt.Sprint(s.saveFilePath, " already exists, overwrite (y/n) ?")}
			s.inputBuffer = ""
			s.state = StateQuestion
			return
		}
		if err != nil {
			s.showAppMessage(fmt.Sprint("Can't save game in ", s.saveFilePath, ": ", err.Error()), StatePlaying)
			return
		}

		if err := s.Save(); err == nil {
			s.running = false
			return
		} else {
			s.showAppMessage(fmt.Sprint("Can't save game in ", s.saveFilePath), StatePlaying)
			return
		}
	case KeyEscape:
		s.inputBuffer = ""
		s.state = StatePlaying
	default:
		s.processBasicInput(event)
	}
}

func normalizeSaveFilePath(path string) string {
	path = strings.TrimSpace(path)
	if path == "" {
		return defaultSaveFileName
	}
	if strings.HasSuffix(strings.ToLower(path), ".sav") {
		return path
	}
	return path + ".sav"
}

func (s *GameSession) handleQuestion(event InputEvent) {
	switch event.Type {
	case KeyYes:
		if MessageSaveOverwrite == s.outputMessage.Kind {
			if err := s.Save(); err == nil {
				s.running = false
			} else {
				s.showAppMessage(fmt.Sprint("Can't save game in ", s.saveFilePath), StatePlaying)
			}
		}
		if MessageGameQuit == s.outputMessage.Kind {
			s.recordFinalScore("quit")
			s.running = false
		}
	case KeyNo:
		if MessageSaveOverwrite == s.outputMessage.Kind {
			s.state = StatePlaying
		}
		if MessageGameQuit == s.outputMessage.Kind {
			s.state = StatePlaying
		}
	}
}

func (s *GameSession) handleGameOver(event InputEvent) {
	switch event.Type {
	case KeyEnter:
		if s.rankings == "" {
			s.rankings = rankingsText(defaultScoreFileName)
		}
		s.state = StateRankings
	case KeyTerminate:
		s.running = false
	}
}

func (s *GameSession) handleRankings(event InputEvent) {
	switch event.Type {
	case KeyEnter, KeyTerminate:
		s.running = false
	}
}

func (s *GameSession) recordFinalScore(outcome string) {
	if err := appendFinalScore(defaultScoreFileName, s.game, outcome); err != nil {
		s.rankings = fmt.Sprintf("%s\n\nCan't save rankings: %v", scoreHeader, err)
		return
	}
	s.rankings = rankingsText(defaultScoreFileName)
}

func (s *GameSession) InputBuffer() string {
	return s.inputBuffer
}
