package app

import (
	"os"
	"path/filepath"
	"rogue/internal/domain"
	"strings"
	"testing"
)

func TestAppendFinalScore(t *testing.T) {
	path := filepath.Join(t.TempDir(), "rogue.scr")
	existing := `

Guildmaster's Hall Of Fame:

100 experience points.    Old killed by a monster on level 2
900 experience points.    Winner won on level 21
`
	if err := os.WriteFile(path, []byte(existing), 0644); err != nil {
		t.Fatalf("write existing rankings: %v", err)
	}

	game := domain.Game{
		LevelID: 4,
		Player:  domain.CreatePlayerDefaults(),
	}
	game.Player.Name = "New"
	game.Player.Health = 0
	game.Player.XP = 500

	if err := appendFinalScore(path, &game, "killed by a monster"); err != nil {
		t.Fatalf("append score: %v", err)
	}

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read rankings: %v", err)
	}

	text := string(data)
	winnerIdx := strings.Index(text, "Winner won on level 21")
	newIdx := strings.Index(text, "New killed by a monster on level 5")
	oldIdx := strings.Index(text, "Old killed by a monster on level 2")
	if winnerIdx < 0 || newIdx < 0 || oldIdx < 0 {
		t.Fatalf("rankings text misses expected entries:\n%s", text)
	}
	if winnerIdx >= newIdx || newIdx >= oldIdx {
		t.Fatalf("rankings are not sorted by experience:\n%s", text)
	}
}

func TestGameOverEnter(t *testing.T) {
	t.Chdir(t.TempDir())

	game := domain.Game{
		Player: domain.CreatePlayerDefaults(),
	}
	game.Player.Name = "Tester"
	game.Player.Health = 0

	session := &GameSession{
		state:   StatePlaying,
		game:    &game,
		running: true,
	}
	session.recordFinalScore("killed by a monster")
	session.state = StateGameOver

	session.HandleInput(InputEvent{Type: KeyEnter})

	if session.state != StateRankings {
		t.Fatalf("expected Rankings, got %v", session.state)
	}
	if !strings.Contains(session.rankings, "Tester killed by a monster on level 1") {
		t.Fatalf("expected rankings to contain final score, got:\n%s", session.rankings)
	}
}

func TestQuitWritesFinalScore(t *testing.T) {
	t.Chdir(t.TempDir())

	game := domain.Game{
		LevelID: 2,
		Player:  domain.CreatePlayerDefaults(),
	}
	game.Player.Name = "Quitter"

	session := &GameSession{
		state:         StateQuestion,
		outputMessage: Message{Kind: MessageGameQuit},
		game:          &game,
		running:       true,
	}

	session.HandleInput(InputEvent{Type: KeyYes})

	if session.running {
		t.Fatalf("expected game to stop after confirmed quit")
	}

	data, err := os.ReadFile(defaultScoreFileName)
	if err != nil {
		t.Fatalf("read rankings: %v", err)
	}
	if !strings.Contains(string(data), "Quitter quit on level 3") {
		t.Fatalf("expected quit score, got:\n%s", string(data))
	}
}
