package raid_plan

import "github.com/funtimecoding/soil/pkg/tool/goraidd/types/raid_change"

type Plan struct {
	Changes []*raid_change.Change
	Dropped []uint
}
