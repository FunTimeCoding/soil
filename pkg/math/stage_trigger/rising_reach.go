package stage_trigger

func (p *Trigger) RisingReach(
	level float64,
	function func(),
) {
	if level > p.highestKnown {
		p.highestKnown = level
	}

	p.RisingReachStages = append(
		p.RisingReachStages,
		Stage{level: level, function: function},
	)
}
