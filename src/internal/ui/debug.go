package ui

import (
	"fmt"
	"rogue/internal/app"
	d "rogue/internal/domain"
)

//nolint:unused
type line struct {
	label string
	value any
}

//nolint:unused
type debugLinesCollector interface {
	Collect(snapshot *app.GameView) []line
}

//nolint:unused
var debugCollectors = []debugLinesCollector{
	fogCollector{},
	tunnelCollector{},
}

//nolint:unused
type tunnelCollector struct{}

//nolint:unused
func (tunnelCollector) Collect(snapshot *app.GameView) []line {
	lines := []line{}

	lines = append(lines, line{"Player", snapshot.Player})
	lines = append(lines, line{"PlayerTile", snapshot.Map[snapshot.Player.Position.Y][snapshot.Player.Position.X].Visibility})
	lines = append(lines, line{"Cheats", snapshot.Cheats})

	for i, r := range snapshot.Rooms {
		if i >= 9 {
			break
		}
		tunnelsNum := 0
		emptyPaths := 0
		for _, d := range r.Doors {
			if len(d.Tunnels) > 0 {
				tunnelsNum += len(d.Tunnels)
				for _, t := range d.Tunnels {
					if t.Path == nil {
						emptyPaths++
					}
				}
			}
		}

		lines = append(lines, line{fmt.Sprintf("%d empty paths num: ", i), emptyPaths})
	}

	return lines
}

//nolint:unused
type fogCollector struct{}

//nolint:unused
func (fogCollector) Collect(snapshot *app.GameView) []line {
	lines := []line{}

	lines = append(lines, line{"Player", snapshot.Player})
	lines = append(lines, line{"PlayerTile", snapshot.Map[snapshot.Player.Position.Y][snapshot.Player.Position.X].Visibility})
	lines = append(lines, line{"Cheats", snapshot.Cheats})

	for i, m := range snapshot.Monsters {
		if i >= 10 {
			lines = append(lines, line{"  ...", fmt.Sprintf("and %d more", len(snapshot.Monsters)-10)})
			break
		}
		lines = append(lines, line{fmt.Sprintf("  Monster[%d]", i), m})
	}

	for i, t := range snapshot.Tunnels {
		if i >= 8 {
			break
		}
		lines = append(lines, line{fmt.Sprintf("  Tunnel[%d].Visible", i), t.Visible})
		lines = append(lines, line{fmt.Sprintf("  Tunnel[%d].Discovered", i), t.Discovered})
	}

	for i, r := range snapshot.Rooms {
		if i >= 8 {
			break
		}
		lines = append(lines, line{fmt.Sprintf("  Room[%d].Visible", i), r.Visible})
		lines = append(lines, line{fmt.Sprintf("  Room[%d].Discovered", i), r.Discovered})
	}

	return lines
}

//nolint:unused
func (v *View) drawDebug(snapshot *app.GameView) {
	const (
		startRowPos      = 0
		startColPos      = 86
		colStep          = 26
		rowStep          = 15
		monstersPerRow   = 3
		playerStatRowPos = hudStatRowPos + 3
	)
	row := startRowPos
	col := startColPos

	// v.screen.PutStr(col, row+0, "MsgQueue len: "+fmt.Sprint(snapshot.Messages.Len()))
	row += 1
	v.screen.PutStr(col, row+0, "LevelID: "+fmt.Sprint(snapshot.Level))

	for monsterIndex, monster := range snapshot.Monsters {
		if monster != nil {
			v.screen.PutStr(col, row+0, "monster.Type: "+fmt.Sprint(monster.Type.String()))
			v.screen.PutStr(col, row+1, "monster.Position: "+fmt.Sprint(monster.Position))
			v.screen.PutStr(col, row+2, "Pos.TT: "+fmt.Sprint(snapshot.Map[monster.Position.Y][monster.Position.X].String()))
			v.screen.PutStr(col, row+3, "Eucl dist to player: "+fmt.Sprintf("%.1f", d.CalcEuclideanDist(monster.Position, snapshot.Player.Position)))
			v.screen.PutStr(col, row+4, "Manh dist to player: "+fmt.Sprintf("%d", d.CalcManhattanDist(monster.Position, snapshot.Player.Position)))
			v.screen.PutStr(col, row+5, "monster.Health: "+fmt.Sprint(monster.Health))
			v.screen.PutStr(col, row+6, "Alive: "+fmt.Sprint(monster.IsAlive()))
			v.screen.PutStr(col, row+7, "monster.Hostility: "+fmt.Sprint(monster.Hostility))
			v.screen.PutStr(col, row+8, "monster.Strength: "+fmt.Sprint(monster.Strength))
			v.screen.PutStr(col, row+9, "monster.Visible: "+fmt.Sprint(monster.Visible))
			v.screen.PutStr(col, row+10, "monster.Dexterity: "+fmt.Sprint(monster.Dexterity))
			v.screen.PutStr(col, row+11, "monster.Chasing: "+fmt.Sprint(monster.Chasing))
			v.screen.PutStr(col, row+12, "monster.Fighting: "+fmt.Sprint(monster.Fighting))
			col += colStep
		}
		if (monsterIndex+1)%monstersPerRow == 0 {
			col = startColPos
			row += rowStep
		}
	}

	v.screen.PutStr(0, playerStatRowPos, "PlayerStat: "+fmt.Sprint(snapshot.Player))
	v.screen.PutStr(0, playerStatRowPos+1, "Tile Visibility"+fmt.Sprint(snapshot.Map[snapshot.Player.Position.Y][snapshot.Player.Position.X].Visibility))
	v.screen.PutStr(0, playerStatRowPos+2, "Pos.TT: "+fmt.Sprint(snapshot.Map[snapshot.Player.Position.Y][snapshot.Player.Position.X].String()))

	v.screen.PutStr(0, playerStatRowPos+3, "Tunnels:"+fmt.Sprint(snapshot.Tunnels))
	v.screen.PutStr(0, playerStatRowPos+4, "Rooms:"+fmt.Sprint(snapshot.Rooms))
}
