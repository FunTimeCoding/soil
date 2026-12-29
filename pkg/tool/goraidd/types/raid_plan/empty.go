package raid_plan

func (p *Plan) Empty() bool {
	return len(p.Changes) == 0 && len(p.Dropped) == 0
}
