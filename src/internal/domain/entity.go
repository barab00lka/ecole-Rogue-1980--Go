package domain

import (
	"math"
	"math/rand/v2"
)

/*
	Abstract structs stored here
*/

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

type Effect struct {
	*Item
	startedAt int
}

type Player struct {
	Unit
	Name string
	Inventory
	Effects    []Effect
	TurnsAlive int // сколько ходов жив
}
