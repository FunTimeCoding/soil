package stage_trigger

func (p *Trigger) SteadyGreater(
	level float64,
	function func(),
) {
	p.SteadyGreaterStages = append(
		p.SteadyGreaterStages,
		Stage{level: level, function: function},
	)
}
