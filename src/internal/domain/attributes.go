package domain

import (
	"fmt"
	"strings"
)

type Attributes struct {
	MaxHealth int
	Health    int
	Dexterity int // chance to inflict damage (max 100%)
	Strength  int
	Value     int // for treasures
	XP        int
	Turns     int
}

func (a *Attributes) String() string {
	var builder strings.Builder

	if a.Health > 0 {
		fmt.Fprintf(&builder, "Health: %d, ", a.Health)
	}

	if a.Dexterity > 0 {
		fmt.Fprintf(&builder, "Dexterity: %d, ", a.Dexterity)
	}

	if a.Strength > 0 {
		fmt.Fprintf(&builder, "Strength: %d, ", a.Strength)
	}

	if a.XP > 0 {
		fmt.Fprintf(&builder, "XP: %d, ", a.XP)
	}

	if a.Value > 0 {
		fmt.Fprintf(&builder, "Value: %d, ", a.Value)
	}

	return strings.Trim(builder.String(), ", ")
}

func (a *Attributes) Add(other Attributes) {
	a.Health += other.Health
	a.MaxHealth += other.MaxHealth
	a.Dexterity += other.Dexterity
	a.Strength += other.Strength
	a.XP += other.XP
	a.Value += other.Value
}

func (a *Attributes) Sub(other Attributes) {
	a.Health -= other.Health
	a.MaxHealth -= other.MaxHealth
	a.Dexterity -= other.Dexterity
	a.Strength -= other.Strength
	a.XP -= other.XP
	a.Value -= other.Value
}
