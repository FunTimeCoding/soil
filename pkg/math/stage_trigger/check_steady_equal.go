package stage_trigger

func (p *Trigger) checkSteadyEqual(now float64) {
	for _, stage := range p.SteadyEqualStages {
		if now == stage.level {
			stage.function()
		}
	}
}
