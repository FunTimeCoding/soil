package stage_trigger

func (p *Trigger) RisingCross(
	level float64,
	function func(),
) {
	p.RisingCrossStages = append(
		p.RisingCrossStages,
		Stage{level: level, function: function},
	)
}
