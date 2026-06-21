package storage

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"

	"rogue/internal/domain"
)

// GameDTO is a serializable mirror of domain.Game.
// The only difference is Items: we use string keys ("x,y") instead of Position.
type GameDTO struct {
	Over         bool                    `json:"over"`
	LevelID      int                     `json:"levelId"`
	Exit         domain.Entity           `json:"exit"`
	Map          domain.Map              `json:"map"`      // domain.Map must be JSON-serializable
	Player       domain.Player           `json:"player"`   // domain.Player must be JSON-serializable
	Rooms        []*domain.Room          `json:"rooms"`    // assume *Room has json tags
	Tunnels      []*domain.Tunnel        `json:"tunnels"`  // assume *Tunnel has json tags
	Doors        []*domain.Door          `json:"doors"`    // assume *Door has json tags
	Monsters     []*domain.Monster       `json:"monsters"` // assume *Monster has json tags
	Items        map[string]*domain.Item `json:"items"`    // string key: "x,y"
	TurnsCounter int                     `json:"turnsCounter"`
	Cheats       domain.Cheats           `json:"cheats"`       // assume Cheats is serializable
	Statistics   domain.Statistics       `json:"statistics"`   // assume Statistics is serializable
	MessageQueue *domain.MessageQueue    `json:"messageQueue"` // assume MessageQueue is serializable
}

// SaveData wraps the DTO for the save file (can include versioning later).
type SaveData struct {
	Game GameDTO `json:"game"`
}

// GameToDTO converts a domain.Game to a serializable GameDTO.
func GameToDTO(g *domain.Game) GameDTO {
	// Convert the Items map
	items := make(map[string]*domain.Item, len(g.Items))
	for pos, item := range g.Items {
		key := fmt.Sprintf("%d,%d", pos.X, pos.Y)
		items[key] = item
	}

	return GameDTO{
		Over:         g.Over,
		LevelID:      g.LevelID,
		Exit:         g.Exit,
		Map:          g.Map,
		Player:       g.Player,
		Rooms:        g.Rooms,
		Tunnels:      g.Tunnels,
		Doors:        g.Doors,
		Monsters:     g.Monsters,
		Items:        items,
		TurnsCounter: g.TurnsCounter,
		Cheats:       g.Cheats,
		Statistics:   g.Statistics,
		MessageQueue: g.MessageQueue,
	}
}

// DTOToGame converts a GameDTO back to a domain.Game.
func DTOToGame(dto GameDTO) *domain.Game {
	// Rebuild the Items map with Position keys
	items := make(map[domain.Position]*domain.Item, len(dto.Items))
	for key, item := range dto.Items {
		var pos domain.Position
		_, err := fmt.Sscanf(key, "%d,%d", &pos.X, &pos.Y)
		if err != nil {
			// If the key is malformed, skip or panic; here we skip and log.
			// In production, you might want to return an error.
			continue
		}
		items[pos] = item
	}

	return &domain.Game{
		Over:         dto.Over,
		LevelID:      dto.LevelID,
		Exit:         dto.Exit,
		Map:          dto.Map,
		Player:       dto.Player,
		Rooms:        dto.Rooms,
		Tunnels:      dto.Tunnels,
		Doors:        dto.Doors,
		Monsters:     dto.Monsters,
		Items:        items,
		TurnsCounter: dto.TurnsCounter,
		Cheats:       dto.Cheats,
		Statistics:   dto.Statistics,
		MessageQueue: dto.MessageQueue,
	}
}

// SaveGame writes the save data to a JSON file.
func SaveGame(saveFilePath string, game *domain.Game) error {
	dto := GameToDTO(game)
	saveData := SaveData{Game: dto}

	jsondata, err := json.MarshalIndent(saveData, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(saveFilePath, jsondata, 0644)
}

// LoadGame reads the save file and returns a domain.Game.
func LoadGame(saveFilePath string) (*domain.Game, error) {
	jsondata, err := os.ReadFile(saveFilePath)
	if err != nil {
		return nil, err
	}

	var saveData SaveData
	err = json.Unmarshal(jsondata, &saveData)
	if err != nil {
		return nil, err
	}

	return DTOToGame(saveData.Game), nil
}

// CheckFile checks if a file exists and whether it's a directory.
func CheckFile(filePath string) (exists bool, isDir bool, err error) {
	info, err := os.Stat(filePath)

	if errors.Is(err, os.ErrNotExist) {
		return false, false, nil
	}

	if err != nil {
		return false, false, err
	}

	return true, info.IsDir(), nil
}
