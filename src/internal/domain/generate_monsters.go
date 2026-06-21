package domain

import (
	"math"
	"math/rand/v2"
)

// Spawns monsters in the given room.
// If chance <= 0, none are spawned.
// If 0 < chance <= 1, it spawns one monster with probability = chance.
// If chance > 1, it spawns floor(chance) monsters guaranteed, plus one additional
// monster with probability = chance - floor(chance).
func (g *Game) SpawnMonstersWithChance(r *Room, chance float32) {
	if chance <= 0 {
		return
	}
	// Determine how many monsters to spawn
	base := int(math.Floor(float64(chance)))
	remainder := chance - float32(base)

	total := base
	if remainder > 0 && rand.Float32() < remainder {
		total++
	}
	for i := 0; i < total; i++ {
		// calculate random position for new monster inside room's Rect
		p := r.Rect.GetRandInside()
		for g.IsMonsterAtPosition(p) { // to not collide with other monsters
			p = r.Rect.GetRandInside()
		}

		newMonster := SpawnMonster(g.LevelID, p, MonsterType(rand.IntN(int(MonsterTotalNum))))
		g.Monsters = append(g.Monsters, newMonster) // And to the game structure
	}
}
