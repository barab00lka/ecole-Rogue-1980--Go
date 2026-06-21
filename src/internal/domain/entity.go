package domain

import (
	"math"
	"math/rand/v2"
)

/*
	Abstract structs stored here
*/

// Entity or any movable thing that can be placed on the Game Map
type Object interface {
	CanMoveTo(p Position, m *Map) bool
	Pos() Position
	MoveByDir(d Position)
	Tile() TileType // Returns TileType for given Entity
}

// Player and Monster (Unit with Attributes)
type Character interface {
	IsAlive() bool
}

type ID uint64

// Base object in the game. Everything is an object
type Entity struct {
	Position
	Visibility
	ID
}

func NewEntity(p Position) Entity {
	return Entity{ID: ID(rand.Uint64N(math.MaxUint64)), Position: p}
}

type Player struct {
	Unit
	Name string
	Inventory
}
