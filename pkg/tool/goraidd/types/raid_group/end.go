package raid_group

import "time"

func (g *Group) End() time.Time {
	return g.Fights[len(g.Fights)-1].End
}
