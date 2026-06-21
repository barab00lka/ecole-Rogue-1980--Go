package domain_test

import (
	"fmt"
	"rogue/internal/domain"
	"testing"
)

func TestGenerateTunnels(t *testing.T) {
	game := &domain.Game{}
	game.Rooms = game.GenerateRooms()
	game.Tunnels = game.GenerateTunnels()
	game.Doors = game.GenerateDoors()
	game.PrintObjectsMap()
	fmt.Printf("Doors: %d\n", len(game.Doors))
}
