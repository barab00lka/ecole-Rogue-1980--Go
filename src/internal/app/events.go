package app

type GameState int

const (
	StateStartInput GameState = iota
	StatePlaying
	StateInventory
	StateSavePathInput
	StateQuestion
	StateMessageWait
	StateGameOver
	StateRankings
)

type InputKey int

const (
	None InputKey = iota
	KeyRune
	KeyEnter
	KeyEscape
	KeyBackspace
	KeyUp
	KeyDown
	KeyLeft
	KeyRight
	KeyUpRight
	KeyUpLeft
	KeyDownRight
	KeyDownLeft
	KeyDownStaircase
	KeySkip
	KeyTerminate
	KeyYes
	KeyNo
	KeySave
	KeyElixirs
	KeyScrolls
	KeyFood
	KeyWeapons
	KeyArmor
	KeyInventory
	KeyItemID
	KeyIllegal
)

type InputEvent struct {
	Type   InputKey
	Symbol string
}

func (s *GameSession) runeEvent(text string) InputKey {
	ev := KeyRune
	switch s.state {
	case StatePlaying:
		switch text {
		case "w":
			ev = KeyUp
		case "a":
			ev = KeyLeft
		case "s":
			ev = KeyDown
		case "d":
			ev = KeyRight
		case "S":
			ev = KeySave
		case ".":
			ev = KeySkip
		case ">":
			ev = KeyDownStaircase
		case "Q":
			ev = KeyTerminate
		case "i":
			ev = KeyInventory
		case "h":
			ev = KeyWeapons
		case "j":
			ev = KeyFood
		case "k":
			ev = KeyElixirs
		case "e":
			ev = KeyScrolls
		}
	case StateMessageWait:
		switch text {
		case " ":
			ev = KeySkip
		}
	case StateQuestion:
		switch text {
		case "y":
			ev = KeyYes
		case "n":
			ev = KeyNo
		}
	case StateInventory:
		switch text {
		case "0", "1", "2", "3", "4", "5", "6", "7", "8", "9":
			ev = KeyItemID
		}
	case StateGameOver, StateRankings:
		switch text {
		case "\r", "\n":
			ev = KeyEnter
		}
	}
	return ev
}
