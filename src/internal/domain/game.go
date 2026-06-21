package domain

const (
	LevelMax = 21
)

// Основная структура игры
type Game struct {
	Over         bool
	LevelID      int // 0-20. Level generation relies on this number
	Exit         Entity
	Map                     // 2D array representing common game map of the level
	Player       Player     // Main Player entity
	Rooms        []*Room    // Room objects
	Tunnels      []*Tunnel  // Tunnel objects
	Doors        []*Door    // Door objects
	Monsters     []*Monster // Monster entities
	Items        map[Position]*Item
	TurnsCounter int // счетчик ходов
	Cheats
	Statistics
	*MessageQueue // Очередь сообщений о событиях в игре
}

type Map [MapRows][MapCols]Tile // игровое поле

// Клетка игрового поля
type Tile struct {
	TileType // тип клетки
	Visibility
}

type TileType int

const (
	TileSpace TileType = iota
	TileWall
	TileFloor
	TileStairs
	TileTunnelSpace

	TileDoor // generic, pre door open-and-close logic
	TileDoorOpened
	TileDoorClosedNoLock
	TileDoorClosedRedLock
	TileDoorClosedBlueLock
	TileDoorClosedGoldLock

	TilePlayer

	TileTreasure
	TilePotion
	TileRedKey
	TileBlueKey
	TileGoldKey
	TileScroll
	TileFood
	TileWeapon

	TileZombie
	TileOgre
	TileVampire
	TileGhost
	TileSnakeMage
	TileMimic
	TileTotalNum // must be the last here
)

const (
	MapRows = 30
	MapCols = 80
)
const (
	InitialMonsterSpawnChance  = 0.5
	InitialTreasureSpawnChance = 0.8
	InitialTreasureDropChance  = 0.8
)

// Movement directions
var (
	Stop = Position{0, 0}

	Up    = Position{0, -1}
	Down  = Position{0, 1}
	Right = Position{1, 0}
	Left  = Position{-1, 0}

	UpRight   = Position{1, -1}
	UpLeft    = Position{-1, -1}
	DownRight = Position{1, 1}
	DownLeft  = Position{-1, 1}
)

type Cheats struct {
	Godmode  bool
	Notarget bool
	Noclip   bool
	Nofog    bool
}

type dcolor string

const (
	DOOR_COLOR_RED    dcolor = "red"     // best lock, before next level exit
	DOOR_COLOR_BLUE   dcolor = "blue"    // base lock
	DOOR_COLOR_GOLDER dcolor = "golden"  // better lock
	DOOR_COLOR_NOLOCK dcolor = "no lock" // no lock
)

type Visibility struct {
	Visible    bool
	Discovered bool
}

func (v *Visibility) SetVisibility(b bool) {
	v.Visible = b
	if b && !v.Discovered {
		v.Discovered = true
	}
}

type Door struct {
	Entity
	Color   dcolor
	Opened  bool
	Tunnels []*Tunnel
}

type Room struct {
	Entity
	Doors []*Door
	Rect  Rectangle // границы комнаты на общем игровом поле
}

type Rectangle struct {
	Min, Max Position // min - левый верхний угол комнаты, max - правый низ
}

type Tunnel struct {
	Entity
	Path      []Position // путь, по которому проходит туннель
	Doors     []*Door
	startRoom *Room
	endRoom   *Room
	positions map[Position]struct{}
}

func (g *Game) IsMonsterAtPosition(p Position) bool {
	for _, m := range g.Monsters {
		if m.Position == p {
			return true
		}
	}

	return false
}

func (g *Game) GetMonsterAtPosition(p Position) (*Monster, bool) {
	for _, m := range g.Monsters {
		if m.Position == p {
			return m, true
		}
	}

	return nil, false
}

func (g *Game) GetItemAtPosition(p Position) (*Item, bool) {
	item, ok := g.Items[p]
	return item, ok
}

func (g *Game) IsItemAtPosition(p Position) bool {
	_, ok := g.Items[p]
	return ok
}

func (g *Game) AddItem(p Position, item *Item) bool {
	if _, hasItem := g.GetItemAtPosition(p); hasItem {
		return false
	}

	g.Items[p] = item
	return true
}

func (g *Game) IsExit(p Position) bool {
	return g.Exit.Position == p
}
