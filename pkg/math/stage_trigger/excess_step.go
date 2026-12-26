package stage_trigger

func (p *Trigger) ExcessStep(
	hundredPercent float64,
	percent float64,
	function func(),
) {
	p.ExcessStepStages = append(
		p.ExcessStepStages,
		ExcessStage{
			full:     hundredPercent,
			percent:  percent,
			function: function,
		},
	)
}
