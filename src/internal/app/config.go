package app

import (
	"flag"
)

const (
	defaultPlayerName    = "Rogach"
	defaultSaveFileName  = "rogue.sav"
	defaultScoreFileName = "rogue.scr"
)

type GameFlags struct {
	SaveFilePath *string
	Cheats
}

type Cheats struct {
	GodMode  *bool
	NoClip   *bool
	NoFog    *bool
	NoTarget *bool
	Level    *int
}

func ParseFlags() GameFlags {
	var flags GameFlags
	flags.GodMode = flag.Bool("god", false, "Enable god mode (invincibility)")
	flags.NoTarget = flag.Bool("notarget", false, "Monsters don't target the player")
	flags.NoClip = flag.Bool("noclip", false, "Player can move through walls")
	flags.NoFog = flag.Bool("nofog", false, "Fog of war is not rendered")
	flags.Level = flag.Int("level", 0, "Start game from level n")
	flag.Parse()

	args := flag.Args()
	if len(args) > 0 {
		flags.SaveFilePath = &args[0]
	}
	return flags
}
