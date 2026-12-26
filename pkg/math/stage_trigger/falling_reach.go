package stage_trigger

func (p *Trigger) FallingReach(
	level float64,
	function func(),
) {
	p.FallingReachStages = append(
		p.FallingReachStages,
		Stage{level: level, function: function},
	)
}
