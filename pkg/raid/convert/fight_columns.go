package convert

import (
	"github.com/funtimecoding/soil/pkg/notation"
	"github.com/funtimecoding/soil/pkg/raid/elite"
	"github.com/funtimecoding/soil/pkg/time"
)

func FightColumns(f *elite.Fight) map[string]any {
	alliedTeamIdentifier := 0

	if len(f.Players) > 0 {
		alliedTeamIdentifier = f.Players[0].TeamIdentifier
	}

	enemyCount := 0
	enemyTeams := map[int]int{}

	for _, target := range f.Targets {
		if target.TeamIdentifier == 0 {
			continue
		}

		enemyCount++
		enemyTeams[target.TeamIdentifier]++
	}

	return map[string]any{
		"timestamp": time.Parse(
			"2006-01-02 15:04:05 -07:00",
			f.TimeStartStd,
		),
		"duration_ms":    f.DurationMS,
		"map_id":         f.MapIdentifier,
		"map_name":       f.FightName,
		"allied_count":   len(f.Players),
		"allied_team_id": alliedTeamIdentifier,
		"enemy_count":    enemyCount,
		"enemy_teams":    string(notation.Marshal(enemyTeams)),
		"success":        f.Success,
		"enriched":       true,
	}
}
