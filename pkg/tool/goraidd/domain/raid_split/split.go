package raid_split

import (
	"github.com/funtimecoding/soil/pkg/tool/goraidd/constant"
	"github.com/funtimecoding/soil/pkg/tool/goraidd/types/raid_group"
	"github.com/funtimecoding/soil/pkg/tool/goraidd/types/squad_fight"
	"slices"
)

func Split(fights []*squad_fight.Fight) []*raid_group.Group {
	var result []*raid_group.Group
	var current *raid_group.Group
	var led *squad_fight.Fight

	for _, f := range fights {
		if current == nil || begins(current, led, f) {
			current = raid_group.New()
			led = nil
			result = append(result, current)
		}

		current.Fights = append(current.Fights, f)

		if len(f.Leaders) > 0 {
			led = f
		}
	}

	return slices.DeleteFunc(
		result,
		func(g *raid_group.Group) bool {
			return len(g.Fights) < constant.RaidMinimum
		},
	)
}
