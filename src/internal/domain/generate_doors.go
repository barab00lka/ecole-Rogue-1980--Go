package domain

import (
	"math/rand/v2"
)

// GenerateDoors создает двери в комнатах
func (g *Game) GenerateDoors() []*Door {
	doors := []*Door{}

	for _, room := range g.Rooms {
		doorsPerRoom := rand.IntN(2) + 2 // 2-3 двери в комнате

		// получаем все грани прямоугольника
		edges := room.Rect.GetEdges()
		idxs := rand.Perm(len(edges))
		for i := range idxs {
			if doorsPerRoom == 0 {
				break
			}

			if len(edges[i]) == 2 { // у ребра длиной 2 нет неугловых точек
				continue
			}

			// нам нужна неугловая точка на ребре
			idx := get_random_in_range(1, len(edges[i])-2) // не 0 и не последний
			doorPosition := edges[i][idx]
			door := &Door{Entity: Entity{Position: doorPosition}, Color: DOOR_COLOR_NOLOCK, Opened: true} //TODO true while no door opening mechanism implemented
			doors = append(doors, door)
			room.Doors = append(room.Doors, door)
			doorsPerRoom -= 1
		}
	}

	return doors
}
