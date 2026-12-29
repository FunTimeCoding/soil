package raid_comparison

import (
	"github.com/funtimecoding/soil/pkg/raid/model/fight"
	"github.com/funtimecoding/soil/pkg/raid/model/raid"
	"github.com/funtimecoding/soil/pkg/tool/goraidd/types/raid_change"
	"slices"
)

func same(
	c *raid_change.Change,
	r raid.Raid,
	fights []fight.Fight,
) bool {
	if c.Identifier == 0 || c.Name != r.Name || c.Running != r.Running ||
		!c.Date.Equal(r.Date) {
		return false
	}

	var attached []string

	for _, f := range fights {
		if f.RaidIdentifier != nil && *f.RaidIdentifier == c.Identifier {
			attached = append(attached, f.Filename)
		}
	}

	return slices.Equal(attached, c.Filenames)
}
