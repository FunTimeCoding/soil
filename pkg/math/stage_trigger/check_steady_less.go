package stage_trigger

func (p *Trigger) checkSteadyLess(now float64) {
	for _, stage := range p.SteadyLessStages {
		if now < stage.level {
			stage.function()
		}
	}
}
