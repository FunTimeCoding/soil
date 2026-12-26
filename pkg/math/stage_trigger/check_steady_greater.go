package stage_trigger

func (p *Trigger) checkSteadyGreater(now float64) {
	for _, stage := range p.SteadyGreaterStages {
		if now > stage.level {
			stage.function()
		}
	}
}
