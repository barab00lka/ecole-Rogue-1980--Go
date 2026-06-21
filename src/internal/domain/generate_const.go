package domain

const (
	ROOM_AREA_STEP  = 1 // зона вокруг комнаты по которой не может быть проложен тоннель
	ROOMS_IN_HEIGHT = 3
	ROOMS_IN_WIDTH  = 3

	MIN_ROOM_WIDTH  = 6 + ROOM_AREA_STEP*2
	MIN_ROOM_HEIGHT = 5 + ROOM_AREA_STEP*2
	MAX_ROOM_WIDTH  = 20
	MAX_ROOM_HEIGHT = 8
	ROOM_NUMS       = (ROOMS_IN_WIDTH * ROOMS_IN_HEIGHT)

	REGION_WIDTH        = 26
	REGION_HEIGHT       = 10
	REGION_BORDER_WIDTH = 2 // we need at least 3 tiles width between room to make a path, 2 grants 4 tiles
	DEAD_ENDS_NUM       = 3
)
