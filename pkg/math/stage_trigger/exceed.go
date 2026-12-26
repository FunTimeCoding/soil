package stage_trigger

func (p *Trigger) Exceed(
	level float64,
	function func(),
) {
	p.ExceedStages = append(
		p.ExceedStages,
		Stage{level: level, function: function},
	)
}
