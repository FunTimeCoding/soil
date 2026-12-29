package raid_comparison

import (
	"github.com/funtimecoding/soil/pkg/raid/model/fight"
	"github.com/funtimecoding/soil/pkg/tool/goraidd/types/raid_group"
)

func within(
	g *raid_group.Group,
	fights []fight.Fight,
) []fight.Fight {
	var result []fight.Fight

	for _, f := range fights {
		if !f.Timestamp.Before(g.Start()) && !f.Timestamp.After(g.End()) {
			result = append(result, f)
		}
	}

	return result
}
