package stage_trigger

func (p *Trigger) Determine(
	past float64,
	now float64,
) {
	if now > past {
		p.checkRisingReach(past, now)
		p.checkRisingCross(past, now)
		p.checkExceed(past, now)
		p.checkExcessStep(past, now)
	} else if past > now {
		p.checkFallingCross(past, now)
		p.checkFallingReach(past, now)
	} else {
		p.checkSteadyLess(now)
		p.checkSteadyEqual(now)
		p.checkSteadyGreater(now)
	}
}
