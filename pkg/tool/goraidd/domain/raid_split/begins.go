package raid_split

import (
	"github.com/funtimecoding/soil/pkg/tool/goraidd/constant"
	"github.com/funtimecoding/soil/pkg/tool/goraidd/types/raid_group"
	"github.com/funtimecoding/soil/pkg/tool/goraidd/types/squad_fight"
)

func begins(
	current *raid_group.Group,
	led *squad_fight.Fight,
	next *squad_fight.Fight,
) bool {
	if next.Start.Sub(current.End()) > constant.QuietPeriod {
		return true
	}

	if led == nil || len(next.Leaders) == 0 || next.SharesLeader(led) {
		return false
	}

	return next.SharedPeople(led) < constant.SquadShare
}
