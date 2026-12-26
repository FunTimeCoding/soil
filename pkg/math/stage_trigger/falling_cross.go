package stage_trigger

func (p *Trigger) FallingCross(
	level float64,
	function func(),
) {
	if level > p.highestKnown {
		p.highestKnown = level
	}

	p.FallingCrossStages = append(
		p.FallingCrossStages,
		Stage{level: level, function: function},
	)
}
