package domain

import (
	"fmt"
	"math/rand/v2"
)

func (g *Game) GenerateTunnels() []*Tunnel {
	// Создаем сетку препятствий
	obstacles := g._generateObstaclesForTunnels()

	tunnels := []*Tunnel{}
	// создаем тупики - фейковые комнаты
	//deadEnds := g.GenerateDeadEnd(obstacles)

	// Определяем последовательность комнат для связки
	rooms := []*Room{
		g.Rooms[0], g.Rooms[1], g.Rooms[2],
		g.Rooms[5], g.Rooms[4], g.Rooms[3],
		g.Rooms[6], g.Rooms[7], g.Rooms[8],
	}

	/*
		у нас есть двери, есть предыдущая и текущая комнаты
		берем по одной двери без тоннеля из комнат и соединяем
		Повторяем для всех комнат
		В итоге остаются двери без туннелей. Перемешиваем, соединяем
		Если осталась одна дверь без тоннеля, то мы ищем точку - центр квадрата 3х3 без препятствий, строим путь. Там будет тупик. Или выход.
	*/
	if len(rooms) == 0 {
		return tunnels
	}

	const getAttempts = 10
	for i := 1; i < len(rooms); i++ {
		if len(rooms[i-1].Doors) == 0 || len(rooms[i].Doors) == 0 {
			fmt.Printf("no doors in room\n")
			continue
		}

		for range getAttempts {
			startDoor := rooms[i-1].Doors[rand.N(len(rooms[i-1].Doors))]
			endDoor := rooms[i].Doors[rand.N(len(rooms[i].Doors))]

			startPorch, _ := rooms[i-1].GetPorchCell(startDoor)
			endPorch, _ := rooms[i].GetPorchCell(endDoor)
			// Вызываем новую функцию для создания туннеля между крыльцами - клетками перед дверьми вне комнаты
			tunnel := g._generateTunnelBetweenDoors(startPorch, endPorch, obstacles)
			if tunnel != nil {
				tunnels = append(tunnels, tunnel)
				startDoor.Tunnels = append(startDoor.Tunnels, tunnel)
				endDoor.Tunnels = append(endDoor.Tunnels, tunnel)
				// добавляем туннель в сетку препятствий с приоритетом
				obstacles.SetManyPriority(tunnel.Path)
				break
			}
		}
	}

	// TODO with color doors mechanics, reachibility must be checked
	return tunnels
}

func (g *Game) _generateObstaclesForTunnels() *ObstaclesGrid {
	obstacles := NewGrid(MapRows, MapCols)

	for _, room := range g.Rooms {
		// создаем прямоугольник чуть больше, чем комната, чтобы туннели не шли вплотную к стенам
		rect := room.Rect.Resize(ROOM_AREA_STEP)
		// все точки прямоугольника, кроме крылец, - препятствия
		obstacles.SetManyObstacles(rect.GetPoints())
		// крыльца отдельно помечаем как приоритет
		for _, d := range room.Doors {
			porchcell, err := room.GetPorchCell(d)
			if err != nil {
				fmt.Printf("no porch for door\n") // TODO rewrite to log
				continue
			}
			obstacles.SetPriority(porchcell)
		}
	}

	return obstacles
}

// GenerateTunnelBetweenDoors создает туннель между двумя клетками перед дверьми, сами двери в тоннель входить не могут
func (g *Game) _generateTunnelBetweenDoors(start, end Position, obstacles *ObstaclesGrid) *Tunnel {

	// Находим путь между дверями
	path := Find(start, end, obstacles, int(cellAvoid))

	// Возвращаем новый туннель из очищенного куска пути
	return NewTunnel(path, nil, nil) // Not allowed to panic :-|
}

func (g *Game) GenerateDeadEnd(obstacles *ObstaclesGrid) *Room {
	// ищем на карте точку, которая не в комнате, не препятствие и не приоритет (туннель)
	return nil
}
