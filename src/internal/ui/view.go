package ui

import (
	"fmt"
	"rogue/internal/app"
	d "rogue/internal/domain"
	"strings"
	"time"

	tc "github.com/gdamore/tcell/v3"
	"github.com/gdamore/tcell/v3/color"
)

type View struct {
	screen   tc.Screen
	numLock  bool
	capsLock bool
	debug
}

type debug struct {
	CollectorIdx int
}

type cellStyle struct {
	symbol     string
	foreground tc.Color
	background tc.Color
	blink      bool
}

const (
	mapRows = d.MapRows
	mapCols = d.MapCols
)

const (
	messageRowPos = 0
	messageColPos = 0

	mapRowPos = 1
	mapColPos = 0

	hudStatRowPos   = mapRows + mapRowPos + 1
	hudStatusRowPos = mapRows + mapRowPos + 2

	initRowPos = 0
	initColPos = 0

	hudNumLockColPos  = 21
	hudCapsLockColPos = 46
	hudTimeColPos     = 76
)

var (
	corridorStyle = cellStyle{
		symbol:     "░",
		background: color.Gray,
		foreground: color.Black,
	}
	floorStyle = cellStyle{
		symbol:     "·",
		foreground: color.Green,
	}
	fogStyle = cellStyle{
		symbol:     "F",
		foreground: color.Black,
	}
	emptyStyle = cellStyle{
		symbol:     " ",
		foreground: color.Default,
	}
	doorStyle = cellStyle{
		symbol:     "╬",
		foreground: color.Orange,
	}
	horizontalWallStyle = cellStyle{
		symbol:     "═",
		foreground: color.Orange,
	}
	verticalWallStyle = cellStyle{
		symbol:     "║",
		foreground: color.Orange,
	}
	upRightWallStyle = cellStyle{
		symbol:     "╚",
		foreground: color.Orange,
	}
	upLeftWallStyle = cellStyle{
		symbol:     "╝",
		foreground: color.Orange,
	}
	downRightWallStyle = cellStyle{
		symbol:     "╔",
		foreground: color.Orange,
	}
	downLeftWallStyle = cellStyle{
		symbol:     "╗",
		foreground: color.Orange,
	}
	treasureStyle = cellStyle{
		symbol:     "₿", // $ ₿ ᳀
		foreground: color.Gold,
	}
	potionStyle = cellStyle{
		symbol:     "🜫",
		foreground: color.Green,
	}
	goldKeyStyle = cellStyle{
		symbol:     "⚿",
		foreground: color.Yellow,
	}
	blueKeyStyle = cellStyle{
		symbol:     "⚿",
		foreground: color.LightBlue,
	}
	redKeyStyle = cellStyle{
		symbol:     "⚿",
		foreground: color.Red,
	}
	foodStyle = cellStyle{
		symbol:     "♥",
		foreground: color.Red,
	}
	scrollStyle = cellStyle{
		symbol:     "§", // 📖
		foreground: color.Blue,
	}
	weaponStyle = cellStyle{
		symbol:     "↑", // ★
		foreground: color.White,
	}
	playerStyle = cellStyle{
		symbol:     "☺",
		foreground: color.Gold,
	}
	playerInCorridorStyle = cellStyle{
		symbol:     playerStyle.symbol,
		foreground: playerStyle.foreground,
		background: color.None,
	}
	zombieStyle = cellStyle{
		symbol:     "z",
		foreground: color.SpringGreen,
	}
	vampireStyle = cellStyle{
		symbol:     "v",
		foreground: color.Red,
	}
	ghostStyle = cellStyle{
		symbol:     "g",
		foreground: color.WhiteSmoke,
	}
	ogreStyle = cellStyle{
		symbol:     "O",
		foreground: color.Yellow,
	}
	mimicStyle = cellStyle{
		symbol:     "m",
		foreground: color.White,
	}
	snakeStyle = cellStyle{
		symbol:     "s",
		foreground: color.White,
	}
	statStyle = cellStyle{
		foreground: color.Gold,
	}
	stairStyle = cellStyle{
		symbol:     "≡",
		foreground: color.Black,
		background: color.LimeGreen,
		blink:      true,
	}
	captionStyle = cellStyle{
		foreground: color.Black,
		background: color.Gray,
	}
	logStyle = cellStyle{
		foreground: color.LightGray,
	}
	logContinueStyle = cellStyle{
		foreground: color.White,
	}
)

// for mimic
var ItemStyles = []cellStyle{treasureStyle, potionStyle, foodStyle, scrollStyle, weaponStyle}

func NewView() (*View, error) {
	v := View{}
	screen, err := tc.NewScreen(tc.OptAdvancedKeys(true))
	if err != nil {
		return nil, err
	}
	if err = screen.Init(); err != nil {
		return nil, err
	}

	v.screen = screen
	v.screen.DisableMouse()
	v.screen.DisablePaste()
	v.screen.DisableFocus()
	v.screen.HideCursor()

	return &v, nil
}

func (v *View) Close() {
	if v.screen != nil {
		v.screen.Clear()
		v.screen.Fini()
	}
}

func (v *View) Render(snapshot *app.GameView) {
	v.screen.Clear()

	switch snapshot.State {
	case app.StatePlaying:
		v.screen.HideCursor()
		v.drawGame(snapshot)
		v.drawHUD(snapshot)
		// v.drawDebug(snapshot) // remove in prod
	case app.StateMessageWait:
		v.screen.HideCursor()
		v.drawGame(snapshot)
		v.drawHUD(snapshot)
		// v.drawDebug(snapshot)
	case app.StateSavePathInput:
		v.drawGame(snapshot)
		v.drawHUD(snapshot)
		v.drawSavePrompt(snapshot)
	case app.StateQuestion:
		v.screen.HideCursor()
		v.drawHUD(snapshot)
		v.drawStatusLine(snapshot)
	case app.StateInventory:
		v.screen.HideCursor()
		v.drawHUD(snapshot)
		v.drawInventoryView(snapshot)
	case app.StateStartInput:
		v.drawStartInput(snapshot)
	case app.StateGameOver:
		v.screen.HideCursor()
		v.drawGameOver(snapshot)
	case app.StateRankings:
		v.screen.HideCursor()
		v.drawRankings(snapshot)
	}

	v.screen.Show()
}

func (v *View) drawInventoryView(snapshot *app.GameView) {
	var row int
	for entry := range strings.SplitSeq(snapshot.StatusLine, "\n") {
		v.screen.PutStrStyled(messageColPos, row, entry, tc.StyleDefault)
		row++
	}
}

func (v *View) drawStatusLine(snapshot *app.GameView) int {
	if snapshot.StatusLine != "" {
		logColor := tc.StyleDefault.Foreground(logStyle.foreground)
		v.screen.PutStrStyled(messageColPos, messageRowPos, snapshot.StatusLine, logColor)
		if snapshot.State == app.StateMessageWait {
			continueColor := tc.StyleDefault.Foreground(logContinueStyle.foreground)
			v.screen.PutStrStyled(messageColPos+len(snapshot.StatusLine), messageRowPos, " --More--", continueColor)
		}
	}
	return messageColPos + len(snapshot.StatusLine)
}

func (v *View) drawSavePrompt(snapshot *app.GameView) {
	inputCol := v.drawStatusLine(snapshot)
	v.drawInputBuffer(inputCol, messageRowPos, snapshot)
}

func (v *View) drawGame(snapshot *app.GameView) {
	v.drawStatusLine(snapshot)
	v.drawMap(snapshot)
	v.drawMonsters(snapshot)
	v.drawPlayer(snapshot)
}

func (v *View) drawHUD(snapshot *app.GameView) {
	stat := fmt.Sprintf("Level:%-7dHP:%-12sStr:%-10dExp:%d", snapshot.Level, fmt.Sprintf("%d(%d)", snapshot.Player.Health, snapshot.Player.MaxHealth), snapshot.Player.Strength, snapshot.Player.XP)
	textColor := tc.StyleDefault.Foreground(statStyle.foreground)
	v.screen.PutStrStyled(0, hudStatRowPos, stat, textColor)

	textColor = tc.StyleDefault.Foreground(captionStyle.foreground).Background(captionStyle.background)
	v.screen.PutStrStyled(hudNumLockColPos, hudStatusRowPos, v.numLockStr(), textColor)
	v.screen.PutStrStyled(hudCapsLockColPos, hudStatusRowPos, v.capsLockStr(), textColor)
	v.screen.PutStrStyled(hudTimeColPos, hudStatusRowPos, currTimeStr(), textColor)
}

func (v *View) numLockStr() string {
	if v.numLock {
		return "NUM LOCK"
	}
	return ""
}

func (v *View) capsLockStr() string {
	if v.capsLock {
		return "CAP LOCK"
	}
	return ""
}

func currTimeStr() string {
	return fmt.Sprintf("%5s", time.Now().Format("3:04"))
}

// drawMap draws space, floor and items
func (v *View) drawMap(snapshot *app.GameView) {
	for y, row := range snapshot.Map {
		for x, tile := range row {
			var style cellStyle
			if !tile.Discovered && !tile.Visible {
				v.putMapCell(x, y, fogStyle)
			} else {
				switch tile.TileType {
				case d.TileFloor:
					style = floorStyle
				case d.TileWall:
					style = v.wallVariant(x, y, &snapshot.Map)
				case d.TileSpace:
					style = emptyStyle
				case d.TileStairs:
					style = stairStyle
				case d.TileTunnelSpace:
					style = corridorStyle
				case d.TileDoor:
					style = doorStyle
				case d.TileFood:
					style = foodStyle
				case d.TilePotion:
					style = potionStyle
				case d.TileScroll:
					style = scrollStyle
				case d.TileWeapon:
					style = weaponStyle
				case d.TileTreasure:
					style = treasureStyle
				case d.TileGoldKey:
					style = goldKeyStyle
				case d.TileBlueKey:
					style = blueKeyStyle
				case d.TileRedKey:
					style = redKeyStyle
				}

				v.putMapCell(x, y, style)
			}
		}
	}
}

func (v *View) wallVariant(x, y int, gameMap *[mapRows][mapCols]d.Tile) cellStyle {
	switch {
	case checkWall(x+1, y, gameMap) && checkWall(x, y-1, gameMap):
		return upRightWallStyle
	case checkWall(x-1, y, gameMap) && checkWall(x, y+1, gameMap):
		return downLeftWallStyle
	case checkWall(x+1, y, gameMap) && checkWall(x, y+1, gameMap):
		return downRightWallStyle
	case checkWall(x-1, y, gameMap) && checkWall(x, y-1, gameMap):
		return upLeftWallStyle
	case checkWall(x+1, y, gameMap):
		return horizontalWallStyle
	case checkWall(x, y+1, gameMap):
		return verticalWallStyle
	}
	return verticalWallStyle
}

func checkWall(x, y int, gameMap *[mapRows][mapCols]d.Tile) bool {
	if x < 0 || x >= mapCols || y < 0 || y >= mapRows {
		return false
	}
	switch gameMap[y][x].TileType {
	case d.TileWall,
		d.TileDoor,
		d.TileDoorOpened,
		d.TileDoorClosedNoLock,
		d.TileDoorClosedRedLock,
		d.TileDoorClosedBlueLock,
		d.TileDoorClosedGoldLock,
		d.TilePlayer,
		d.TileZombie,
		d.TileOgre,
		d.TileVampire,
		d.TileGhost,
		d.TileSnakeMage:
		return true
	default:
		return false
	}
}

func (v *View) drawMonsters(s *app.GameView) {
	for _, m := range s.Monsters {
		var style cellStyle
		if !m.Invisible && m.Visible {
			switch m.Type {
			case d.Vampire:
				style = vampireStyle
			case d.Zombie:
				style = zombieStyle
			case d.Ghost:
				style = ghostStyle
			case d.Ogre:
				style = ogreStyle
			case d.Snake:
				style = snakeStyle
			case d.Mimic:
				if m.Chasing {
					style = mimicStyle
				} else {
					style = ItemStyles[s.Level%len(ItemStyles)]
				}
			}
			if s.Map[m.Position.Y][m.Position.X].TileType == d.TileTunnelSpace {
				style.background = color.None
			}
			v.putMapCell(m.X, m.Y, style)
		}
	}
}

func (v *View) drawPlayer(s *app.GameView) {
	style := playerStyle
	if s.Map[s.Player.Position.Y][s.Player.Position.X].TileType == d.TileTunnelSpace {
		style = playerInCorridorStyle
	}
	v.putMapCell(s.Player.X, s.Player.Y, style)
}

func (v *View) putMapCell(x, y int, cell cellStyle) {
	v.screen.Put(x+mapColPos, y+mapRowPos, cell.symbol, tc.StyleDefault.Foreground(cell.foreground).Background(cell.background))
}
