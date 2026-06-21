package domain

type Attributes struct {
	MaxHealth int
	Health    int
	Dexterity int // chance to inflict damage (max 100%)
	Strength  int
	Value     int // for treasures
	XP        int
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
