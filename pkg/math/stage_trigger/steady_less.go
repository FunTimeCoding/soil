package stage_trigger

func (p *Trigger) SteadyLess(
	level float64,
	function func(),
) {
	p.SteadyLessStages = append(
		p.SteadyLessStages,
		Stage{level: level, function: function},
	)
}
