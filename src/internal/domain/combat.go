package domain

import "math/rand/v2"

type FightInfo struct {
	Fighting         bool
	DmgDealtTotal    uint
	DmgReceivedTotal uint
	AttacksTotal     uint
}

// Returns true if attacker lands a hit
func IsHitCheck(attackerDex, defenderDex int) bool {
	if attackerDex <= 0 {
		return false
	}
	if defenderDex <= 0 {
		return true
	}
	chance := float64(attackerDex) / float64(attackerDex+defenderDex)
	return rand.Float64() < chance
}

// Returns damage dealt and true or 0 and false if its a miss (based on dexterities)
func CalculateDamage(attacker *Unit, defender *Unit) (damage int, ok bool) {
	if IsHitCheck(attacker.Dexterity, defender.Dexterity) == false {
		return 0, false
	} else {
		// for Player as attacker Strength stat should be modified by Weapon stats externally
		// for Player as defender damage is dependent on Armor stats
		return int(attacker.Strength), true
	}
}
