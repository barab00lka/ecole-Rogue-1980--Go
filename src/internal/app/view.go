package app

import (
	d "rogue/internal/domain"
)

type GameView struct {
	Over     bool
	Level    int
	Map      [d.MapRows][d.MapCols]d.Tile
	Player   d.Player
	Monsters []*d.Monster
	Rooms    []*d.Room
	Tunnels  []*d.Tunnel
	Cheats   d.Cheats

	StatusLine      string
	Rankings        string
	HasMoreMessages bool
	State           GameState
	Statistics      d.Statistics
	InputBuffer     string
}

func buildGameView(s *GameSession) GameView {
	g := s.Snapshot()
	if g.Player.Health < 0 {
		g.Player.Health = 0
	}

	return GameView{
		Over:            g.Over,
		Level:           g.LevelID,
		Map:             g.Map,
		Player:          g.Player,
		Monsters:        g.Monsters,
		Rooms:           g.Rooms,
		Tunnels:         g.Tunnels,
		Cheats:          g.Cheats,
		StatusLine:      s.statusLine(),
		Rankings:        s.rankings,
		HasMoreMessages: s.hasMoreMessages,
		State:           s.state,
		Statistics:      g.Statistics,
		InputBuffer:     s.inputBuffer,
	}
}

func (s *GameSession) statusLine() string {
	switch s.state {
	case StateSavePathInput, StateQuestion, StateInventory:
		return s.outputMessage.Text
	default:
		return s.currentMessage
	}
}
