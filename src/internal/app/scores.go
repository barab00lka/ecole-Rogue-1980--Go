package app

import (
	"errors"
	"fmt"
	"os"
	"regexp"
	"rogue/internal/domain"
	"sort"
	"strings"
)

const scoreHeader = "Guildmaster's Hall Of Fame:"

var scoreLinePattern = regexp.MustCompile(`^\s*(\d+)\s+experience points\.\s+(.+?)\s+(won|quit|killed by .+)\s+on level\s+(\d+)\s*$`)

type scoreEntry struct {
	Experience int
	Name       string
	Outcome    string
	Level      int
}

func appendFinalScore(path string, game *domain.Game, outcome string) error {
	entries, err := loadScores(path)
	if err != nil {
		return err
	}

	entries = append(entries, finalScoreEntry(game, outcome))
	return writeScores(path, entries)
}

func rankingsText(path string) string {
	entries, err := loadScores(path)
	if err != nil {
		return fmt.Sprintf("%s\n\nCan't read rankings: %v", scoreHeader, err)
	}

	return formatScores(entries)
}

func loadScores(path string) ([]scoreEntry, error) {
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	lines := strings.Split(string(data), "\n")
	entries := make([]scoreEntry, 0, len(lines))
	for _, line := range lines {
		entry, ok := parseScoreLine(line)
		if ok {
			entries = append(entries, entry)
		}
	}
	sortScores(entries)
	return entries, nil
}

func writeScores(path string, entries []scoreEntry) error {
	sortScores(entries)
	return os.WriteFile(path, []byte(formatScores(entries)), 0644)
}

func parseScoreLine(line string) (scoreEntry, bool) {
	match := scoreLinePattern.FindStringSubmatch(line)
	if match == nil {
		return scoreEntry{}, false
	}

	var entry scoreEntry
	if _, err := fmt.Sscanf(match[1], "%d", &entry.Experience); err != nil {
		return scoreEntry{}, false
	}
	if _, err := fmt.Sscanf(match[4], "%d", &entry.Level); err != nil {
		return scoreEntry{}, false
	}

	entry.Name = match[2]
	entry.Outcome = match[3]
	return entry, true
}

func finalScoreEntry(game *domain.Game, outcome string) scoreEntry {
	name := strings.TrimSpace(game.Player.Name)
	if name == "" {
		name = defaultPlayerName
	}

	level := game.LevelID + 1
	if outcome == "won" {
		level = domain.LevelMax
	}

	return scoreEntry{
		Experience: game.Player.XP,
		Name:       name,
		Outcome:    outcome,
		Level:      level,
	}
}

func formatScores(entries []scoreEntry) string {
	sortScores(entries)

	var builder strings.Builder
	builder.WriteString("\n\n")
	builder.WriteString(scoreHeader)
	builder.WriteString("\n\n")
	for _, entry := range entries {
		score := fmt.Sprintf("%d experience points.", entry.Experience)
		fmt.Fprintf(&builder, "%-18s %s %s on level %d\n", score, entry.Name, entry.Outcome, entry.Level)
	}

	return builder.String()
}

func sortScores(entries []scoreEntry) {
	sort.SliceStable(entries, func(i, j int) bool {
		return entries[i].Experience > entries[j].Experience
	})
}
