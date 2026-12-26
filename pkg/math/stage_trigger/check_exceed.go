package stage_trigger

func (p *Trigger) checkExceed(
	past float64,
	now float64,
) {
	for _, stage := range p.ExceedStages {
		if now > stage.level && past > stage.level {
			stage.function()
		}
	}
}
