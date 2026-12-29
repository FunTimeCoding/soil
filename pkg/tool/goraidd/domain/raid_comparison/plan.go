package raid_comparison

import (
	"github.com/funtimecoding/soil/pkg/raid/model/fight"
	"github.com/funtimecoding/soil/pkg/raid/model/raid"
	"github.com/funtimecoding/soil/pkg/tool/goraidd/constant"
	"github.com/funtimecoding/soil/pkg/tool/goraidd/types/raid_change"
	"github.com/funtimecoding/soil/pkg/tool/goraidd/types/raid_group"
	"github.com/funtimecoding/soil/pkg/tool/goraidd/types/raid_plan"
	"time"
)

func Plan(
	groups []*raid_group.Group,
	fights []fight.Fight,
	raids []raid.Raid,
	now time.Time,
) *raid_plan.Plan {
	result := raid_plan.New()
	free := make(map[uint]raid.Raid, len(raids))

	for _, r := range raids {
		free[r.Identifier] = r
	}

	for i, g := range groups {
		members := within(g, fights)
		c := raid_change.New(
			g.Name(),
			g.Start(),
			i == len(groups)-1 &&
				now.Sub(g.End()) <= constant.QuietPeriod,
		)

		for _, m := range members {
			c.Filenames = append(c.Filenames, m.Filename)

			if c.Identifier != 0 || m.RaidIdentifier == nil {
				continue
			}

			if _, okay := free[*m.RaidIdentifier]; okay {
				c.Identifier = *m.RaidIdentifier
			}
		}

		if !same(c, free[c.Identifier], fights) {
			result.Changes = append(result.Changes, c)
		}

		delete(free, c.Identifier)
	}

	for _, r := range raids {
		if _, okay := free[r.Identifier]; okay {
			result.Dropped = append(result.Dropped, r.Identifier)
		}
	}

	return result
}
