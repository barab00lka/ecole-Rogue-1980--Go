package domain

func (g *Game) GenerateRooms() []*Room {
	rooms := make([]*Room, 0, ROOM_NUMS)

	for i := range ROOM_NUMS {
		// 1. Random room dimensions
		roomWidth := get_random_in_range(MIN_ROOM_WIDTH, MAX_ROOM_WIDTH)
		roomHeight := get_random_in_range(MIN_ROOM_HEIGHT, MAX_ROOM_HEIGHT)

		// 2. Which region (cell) this room belongs to (grid of regions)
		//    ROOMS_IN_WIDTH = number of regions horizontally
		col := i % ROOMS_IN_WIDTH // column index (0..ROOMS_IN_WIDTH-1)
		row := i / ROOMS_IN_WIDTH // row index

		regionLeft := col * REGION_WIDTH
		regionRight := (col + 1) * REGION_WIDTH
		regionTop := row * REGION_HEIGHT
		regionBottom := (row + 1) * REGION_HEIGHT

		// 3. Valid range for the room's top-left corner (keep 1 tile border inside region)

		minX := regionLeft + REGION_BORDER_WIDTH
		maxX := regionRight - roomWidth - REGION_BORDER_WIDTH // ensures room fits horizontally
		minY := regionTop + REGION_BORDER_WIDTH
		maxY := regionBottom - roomHeight - REGION_BORDER_WIDTH // ensures room fits vertically

		// 4. Choose random top-left corner inside the valid area
		startX := get_random_in_range(minX, maxX)
		startY := get_random_in_range(minY, maxY)

		// 5. Build the rectangle (inclusive bounds)
		room := &Room{
			Rect: Rectangle{
				Min: Position{X: startX, Y: startY},
				Max: Position{X: startX + roomWidth - REGION_BORDER_WIDTH, Y: startY + roomHeight - REGION_BORDER_WIDTH},
			},
		}

		// 6. shrink if too close to game border
		if room.Rect.Min.X-ROOM_AREA_STEP <= 0 || room.Rect.Max.X+ROOM_AREA_STEP == MapCols-1 ||
			room.Rect.Min.Y-ROOM_AREA_STEP <= 0 || room.Rect.Max.Y+ROOM_AREA_STEP == MapRows-1 {
			room.Rect = room.Rect.Resize(-ROOM_AREA_STEP)
		}

		rooms = append(rooms, room)
	}

	return rooms
}
