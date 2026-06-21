package domain

// All moving objects: player and monsters
type Unit struct {
	Entity
	Attributes
	FightInfo
	Sleep bool
}

func (u *Unit) IsAlive() bool {
	return u.Health > 0
}
