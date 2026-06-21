package ui

import (
	"fmt"
	"rogue/internal/app"
	"strings"

	tc "github.com/gdamore/tcell/v3"
	"github.com/gdamore/tcell/v3/color"
)

func (v *View) drawInputBuffer(x, y int, snapshot *app.GameView) {
	buffer := snapshot.InputBuffer
	inputStyle := tc.StyleDefault.Foreground(color.White)
	v.screen.PutStrStyled(x, y, buffer, inputStyle)
	v.screen.ShowCursor(x+len(buffer), y)
}

func (v *View) drawStartInput(snapshot *app.GameView) {
	initialScreen := []string{
		"╔══════════════════════════════════════════════════════════════════════════════╗",
		"║                                                                              ║",
		"║                                                                              ║",
		"║                                                                              ║",
		"║                                                                              ║",
		"║                                                                              ║",
		"║                                                                              ║",
		"║                                                                              ║",
		"║                                                                              ║",
		"║                                                                              ║",
		"║                                                                              ║",
		"║                                                                              ║",
		"║                                                                              ║",
		"║                                                                              ║",
		"║                                                                              ║",
		"║                                                                              ║",
		"║                                                                              ║",
		"║                                                                              ║",
		"║                                                                              ║",
		"║                                                                              ║",
		"║                                                                              ║",
		"╠══════════════════════════════════════════════════════════════════════════════╣",
		"║ Rogue's Name?                                                                ║",
		"╚══════════════════════════════════════════════════════════════════════════════╝"}

	borderStyle := tc.StyleDefault.Foreground(color.Orange)
	namePromptStyle := tc.StyleDefault.Foreground(color.Gray)
	titleStyle := tc.StyleDefault.Foreground(color.Black).Background(color.Gray)
	sectionStyle := tc.StyleDefault.Foreground(color.Fuchsia)
	creditStyle := tc.StyleDefault.Foreground(color.White)
	copyrightStyle := tc.StyleDefault.Foreground(color.Gold)

	for i, row := range initialScreen {
		x := 0
		for _, symbol := range row {
			style := tc.StyleDefault
			switch symbol {
			case '╔', '╗', '╚', '╝', '╠', '╣', '═', '║':
				style = borderStyle
			}
			v.screen.Put(initColPos+x, i+initRowPos, string(symbol), style)
			x++
		}
	}

	drawCentered := func(row int, text string, style tc.Style) {
		const innerWidth = 78
		col := initColPos + 1 + (innerWidth-len(text))/2
		v.screen.PutStrStyled(col, initRowPos+row, text, style)
	}

	drawCentered(2, "Rogue:  GO_P01", titleStyle)
	drawCentered(4, "The game of Rogue was originated by:", sectionStyle)
	drawCentered(6, "Michael C. Toy", creditStyle)
	drawCentered(7, "and", creditStyle)
	drawCentered(8, "Kenneth C.R.C. Arnold", creditStyle)
	drawCentered(10, "Adapted for the <ecole> by:", sectionStyle)
	drawCentered(12, "GO_P01 team", creditStyle)
	drawCentered(14, "Significant design contributions by:", sectionStyle)
	drawCentered(16, "Students and mentors of <ecole>", creditStyle)
	drawCentered(18, "(C) Copyright 2026", copyrightStyle)
	drawCentered(19, "All Rights Reserved", copyrightStyle)
	v.screen.PutStrStyled(initColPos+2, initRowPos+22, "Rogue's Name?", namePromptStyle)
	v.drawInputBuffer(16, 22, snapshot)
}

func (v *View) drawGameOver(snapshot *app.GameView) {
	const (
		fieldWidth = 80
		tombWidth  = 22
		tombTopRow = 6
		grassShift = 5
	)
	startX := initColPos + (fieldWidth-tombWidth)/2
	startY := initRowPos + tombTopRow

	borderStyle := tc.StyleDefault.Foreground(color.Orange)
	textStyle := tc.StyleDefault.Foreground(color.White)
	grassStyle := tc.StyleDefault.Foreground(color.Lime)
	starStyle := tc.StyleDefault.Foreground(color.Red)
	border := []string{
		"╔════════════════════╗",
		"║                    ║",
		"║                    ║",
		"║                    ║",
		"║                    ║",
		"║                    ║",
		"║                    ║",
		"║                    ║",
		"║                    ║",
		"║                    ║",
		"║                    ║",
		"║                    ║",
		"║                    ║",
		"║                    ║",
		"║                    ║",
	}

	for row, line := range border {
		v.screen.PutStrStyled(startX, startY+row, line, borderStyle)
	}

	drawTombText := func(row int, text string) {
		const innerWidth = 20
		if len(text) > innerWidth {
			text = text[:innerWidth]
		}
		col := startX + 1 + (innerWidth-len(text))/2
		v.screen.PutStrStyled(col, startY+row, text, textStyle)
	}

	playerName := snapshot.Player.Name
	drawTombText(3, "REST")
	drawTombText(4, "IN")
	drawTombText(5, "PEACE")
	drawTombText(7, playerName)
	drawTombText(8, "killed by a")
	drawTombText(9, "monster")
	drawTombText(11, fmt.Sprintf("%d Au", snapshot.Player.Treasure()))
	drawTombText(12, "2026")

	v.screen.PutStrStyled(startX+5, startY+14, "*   *   *", starStyle)
	v.screen.PutStrStyled(startX-grassShift, startY+15, "___\\/(\\/)/(\\/ \\\\(//)(\\/)/(\\/__", grassStyle)
	v.screen.PutStrStyled(0, startY+17, "[Press Enter to see rankings]", textStyle)
}

func (v *View) drawRankings(snapshot *app.GameView) {
	textStyle := tc.StyleDefault.Foreground(color.White)
	headerStyle := tc.StyleDefault.Foreground(color.Gold)

	for row, line := range strings.Split(snapshot.Rankings, "\n") {
		style := textStyle
		if line == "Guildmaster's Hall Of Fame:" {
			style = headerStyle
		}
		v.screen.PutStrStyled(0, row, line, style)
	}

	_, height := v.screen.Size()
	v.screen.PutStrStyled(0, height-1, "[Press Enter to exit]", textStyle)
}
