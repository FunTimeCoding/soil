package raid_group

import "time"

func (g *Group) Start() time.Time {
	return g.Fights[0].Start
}
