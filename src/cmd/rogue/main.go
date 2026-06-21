package main

import (
	"os"
	"rogue/internal/app"
	"rogue/internal/ui"
)

func main() {
	var session *app.GameSession
	var err error

	params := app.ParseFlags()
	if params.SaveFilePath == nil {
		session = app.NewGameSession(params.Cheats)
	} else {
		session, err = app.LoadGameSession(*params.SaveFilePath)
		if err != nil {
			_, _ = os.Stderr.WriteString("Error Game load:" + err.Error() + "\n")
			os.Exit(1)
		}
	}

	view, err := ui.NewView()
	if err != nil {
		_, _ = os.Stderr.WriteString("Error GUI init\n")
		os.Exit(1)
	}
	defer view.Close()

	gameLoop(session, view)
}

func gameLoop(session *app.GameSession, view *ui.View) {
	for session.Running() {
		gameView := session.View()
		view.Render(&gameView)

		event := view.ReadEvent()
		session.HandleInput(event)
	}
}
