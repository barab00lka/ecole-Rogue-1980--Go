package domain

import (
	"fmt"
	"math/rand/v2"
	"slices"
)

// Enum for types of monsters
type MonsterType int

// float multipliers
const (
	LOW       = 0.25
	MID       = 0.5
	HIGH      = 0.75
	VERY_HIGH = 0.9
)

// Common monster base ints
const (
	DefHealthMonster    int     = 65
	DefStrengthMonster  int     = 20
	DefHostilityMonster float64 = 7.0
	DefDexterityMonster int     = 50
	DefXPMonster        int     = 5
)

const (
	Ghost MonsterType = iota
	Ogre
	Snake
	Vampire
	Zombie
	Mimic
	MonsterTotalNum
)

// returns attribute + 5% * level (rounded to int)
func LevelModifier(attribute int, level int) int {
	return attribute + ((attribute+10)/20)*level
}

// 25%
func Low(a int) int {
	return ((a + 2) / 4)
}

// 50%
func Mid(a int) int {
	return ((a + 1) / 2)
}

// 75%
func High(a int) int {
	return (Low(a) * 3)
}

// 90%
func VeryHigh(a int) int {
	return ((a*9 + 5) / 10)
}

type Monster struct {
	// Flags
	/* common */
	Unit
	Chasing bool // флаг true с момента агро до самой смерти монстра, изначально false
	/* monster specific */
	Invisible bool // for ghost

	Hostility float64     // distance to player (agro radius) >1 Tile
	Type      MonsterType // enum for which type of monster it is
}

func (m *Monster) Tile() TileType {
	var tile TileType
	switch m.Type {
	case Ghost:
		tile = TileGhost
	case Ogre:
		tile = TileOgre
	case Snake:
		tile = TileSnakeMage
	case Vampire:
		tile = TileVampire
	case Zombie:
		tile = TileZombie
	case Mimic:
		tile = TileMimic
	default:
		tile = 'M'
	}
	return tile
}

// Moves monster in a Direction (checks that can move there)
func (m *Monster) MoveByDir(dir Position) {
	m.Position.AddX(dir.X)
	m.Position.AddY(dir.Y)
}

// Returns pointer to a new monster of specified type with specified position
func SpawnMonster(level int, where Position, _type MonsterType) *Monster {
	new := &Monster{
		Type: _type,
		Unit: Unit{
			FightInfo: FightInfo{},
			Entity:    NewEntity(where),
			Attributes: Attributes{
				Health:    DefHealthMonster,
				Dexterity: DefDexterityMonster,
				Strength:  DefStrengthMonster,
				XP:        DefXPMonster,
			},
		},
		Hostility: DefHostilityMonster,
		Chasing:   false,
	}

	switch new.Type {
	case Ghost:
		new.Strength = LevelModifier(Low(new.Strength), level)
		new.Hostility = float64(LevelModifier(int(new.Hostility*LOW), level))
		new.Health = LevelModifier(Low(new.Health), level)
		new.Dexterity = LevelModifier(High(new.Dexterity), level)
		new.XP = LevelModifier(new.XP, level)
	case Ogre:
		new.Strength = LevelModifier(VeryHigh(new.Strength), level)
		new.Hostility = float64(LevelModifier(int(new.Hostility*MID), level))
		new.Health = LevelModifier(VeryHigh(new.Health), level)
		new.Dexterity = LevelModifier(Low(new.Dexterity), level)
		new.XP = LevelModifier(new.XP, level)
	case Snake:
		new.Strength = LevelModifier(Mid(new.Strength), level)
		new.Hostility = float64(LevelModifier(int(new.Hostility*HIGH), level))
		new.Health = LevelModifier(Low(new.Health), level)
		new.Dexterity = VeryHigh(new.Dexterity) + LevelModifier(new.Dexterity, level)
		new.XP = LevelModifier(new.XP, level)
	case Vampire:
		new.Strength = LevelModifier(Mid(new.Strength), level)
		new.Hostility = float64(LevelModifier(int(new.Hostility*HIGH), level))
		new.Health = LevelModifier(High(new.Health), level)
		new.Dexterity = LevelModifier(High(new.Dexterity), level)
		new.XP = LevelModifier(new.XP, level)
	case Zombie:
		new.Strength = LevelModifier(Mid(new.Strength), level)
		new.Hostility = float64(LevelModifier(int(new.Hostility*MID), level))
		new.Health = LevelModifier(High(new.Health), level)
		new.Dexterity = LevelModifier(Low(new.Dexterity), level)
		new.XP = LevelModifier(new.XP, level)
	case Mimic:
		new.Strength = LevelModifier(Low(new.Strength), level)
		new.Hostility = 1
		new.Health = LevelModifier(High(new.Health), level)
		new.Dexterity = LevelModifier(High(new.Dexterity), level)
		new.XP = LevelModifier(new.XP, level)
	default:
		// 100% ultra monster with no debufs
	}
	return new
}

// Basic Directions for monster moving patterns
var (
	directions = [8]Position{Up, Down, Left, Right, DownLeft, DownRight, UpLeft, UpRight}
)

// returns allowed directions as []Position based on rules for each MonsterType.
func RandMovePattern(t MonsterType) []Position {
	var dir []Position
	switch t {
	case Ghost:
		dir = directions[0:8] // all directions
		rX, rY := get_random_in_range(1, 4), get_random_in_range(1, 4)
		for _, d := range dir { // make it randomly teleport
			d.X += rX
			d.Y += rY
		}
	case Ogre:
		dir = directions[:4] // Up / Down / Left / Right
		dashes := directions[:4]
		for _, d := range dashes { // allow upto 2 tiles per move
			d.X *= 2
			d.Y *= 2
			dir = append(dir, d) // append to basic directions
		}
	case Snake:
		dir = directions[4:] // diagonally only
	case Vampire:
		dir = directions[0:8]
	case Zombie:
		dir = directions[:4]
	default:
		dir = directions[:4]
	}
	return dir
}

// Move the monster within Room.Rectangle using it's random move pattern. Returns new Position of monster for later handling. (Does not change *Monster.Position)
func (m *Monster) RandomMoveInRoom(room *Room) Position {

	// Срез для хранения только валидных (подходящих) позиций
	var validMoves []Position

	// 2. Проверяем каждое направление
	for _, dir := range RandMovePattern(m.Type) {
		newPos := Position{
			X: m.Position.X + dir.X,
			Y: m.Position.Y + dir.Y,
		}

		// Если позиция внутри комнаты — добавляем её в список кандидатов
		if room.Rect.contains(newPos, false) {
			validMoves = append(validMoves, newPos)
		}
	}

	// 3. Если нашли валидные ходы — выбираем один случайный
	if len(validMoves) > 0 {
		// Используем rand.Intn для выбора случайного индекса из списка найденных позиций
		randomIndex := rand.IntN(len(validMoves))
		return validMoves[randomIndex]
	}

	// 4. Если валидных ходов нет (монстр зажат), возвращаем текущую позицию
	return m.Position
}

// Returns true if Monster is allowed to move to the Tile of Map m by Position p
func (monster *Monster) CanMoveTo(p Position, m *Map) bool {

	var forbidden = []TileType{TileSpace, TileWall, TileStairs, TileDoorClosedBlueLock, TileDoorClosedGoldLock, TileDoorClosedRedLock, TileDoorClosedNoLock}

	if slices.Contains(forbidden, m[p.Y][p.X].TileType) {
		return false
	}

	return true
}

// Tries the next best move to be closer to Position p. Returns <Position, true> if there is path without obstacles to p, if no path found, returns <nil, false>
func (m *Monster) MoveTowards(p Position, mp *Map) (Position, bool) {
	/* Alt path generation function without obstaclesGrid */
	allowedTileTypes := []TileType{TileFloor, TileDoor, TileDoorOpened, TileTunnelSpace, TileTreasure}
	var dirs []Position
	switch m.Type {
	case Snake:
		dirs = DIAGONAL_DIRECTIONS
	case Mimic:
		dirs = CARDINAL_DIRECTIONS
	default:
		dirs = RandMovePattern(m.Type)
	}
	return NextStepToward(m.Position, p, mp, allowedTileTypes, dirs)
}

// Attacks enemy reducing its health and doing other things based on MonsterType and returns true. Returns false if attack wasn't successful
func (m *Monster) Attack(enemy *Player) bool {
	var success bool
	var dmg int
	m.AttacksTotal++
	if m.Type == Ogre {
		// Attacks successfully only on even turns
		if (m.AttacksTotal & 1) == 0 {
			enemy.Health -= m.Strength
			success = true
		}
	} else if dmg, success = CalculateDamage(&m.Unit, &enemy.Unit); success {
		switch m.Type {
		case Vampire:
			enemy.MaxHealth -= 5 // reduce player's MaxHealth by 5
		case Snake:
			enemy.Sleep = get_random_in_range(1, 5) == 1 // 20% chance to put player to sleep
		}

		// Reduce enemy's health
		enemy.Health -= int(dmg)
	}
	return success
}

func (t MonsterType) String() string {
	names := map[MonsterType]string{
		Zombie:  "Zombie",
		Ogre:    "Ogre",
		Vampire: "Vampire",
		Ghost:   "Ghost",
		Snake:   "Snake",
		Mimic:   "Mimic",
	}
	if name, ok := names[t]; ok {
		return name
	}
	return fmt.Sprintf("Unknown(%d)", int(t))
}
