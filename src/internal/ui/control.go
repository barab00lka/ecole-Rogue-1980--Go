package ui

import (
	"rogue/internal/app"

	"github.com/gdamore/tcell/v3"
)

func (v *View) ReadEvent() app.InputEvent {
	for ev := range v.screen.EventQ() {
		switch e := ev.(type) {
		case *tcell.EventResize:
			v.screen.Sync()
		case *tcell.EventKey:
			if !e.Pressed() {
				continue
			}
			if isCtrlC(e) {
				return app.InputEvent{Type: app.KeyTerminate}
			}
			switch e.Key() {
			case tcell.KeyCtrlC:
				return app.InputEvent{Type: app.KeyTerminate}
			case tcell.KeyNumLock:
				v.numLock = !v.numLock
				return app.InputEvent{Type: app.None}
			case tcell.KeyCapsLock:
				v.capsLock = !v.capsLock
				return app.InputEvent{Type: app.None}
			case tcell.KeyEsc:
				return app.InputEvent{Type: app.KeyEscape}
			case tcell.KeyEnter:
				return app.InputEvent{Type: app.KeyEnter}
			case tcell.KeyBackspace:
				return app.InputEvent{Type: app.KeyBackspace}
			case tcell.KeyUp:
				return app.InputEvent{Type: app.KeyUp}
			case tcell.KeyDown:
				return app.InputEvent{Type: app.KeyDown}
			case tcell.KeyLeft:
				return app.InputEvent{Type: app.KeyLeft}
			case tcell.KeyRight:
				return app.InputEvent{Type: app.KeyRight}
			case tcell.KeyRune:
				return app.InputEvent{Type: app.KeyRune, Symbol: e.Str()}
			}
		}
	}
	return app.InputEvent{Type: app.KeyIllegal, Symbol: "?"}
}

func isCtrlC(e *tcell.EventKey) bool {
	return e.Key() == tcell.KeyRune && e.Modifiers()&tcell.ModCtrl != 0 && (e.Str() == "c" || e.Str() == "C")
}
