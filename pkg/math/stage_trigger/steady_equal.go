package stage_trigger

func (p *Trigger) SteadyEqual(
	level float64,
	function func(),
) {
	p.SteadyEqualStages = append(
		p.SteadyEqualStages,
		Stage{level: level, function: function},
	)
}
