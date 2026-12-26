package stage_trigger

import "github.com/funtimecoding/soil/pkg/math/level_crossing"

func (p *Trigger) checkRisingCross(
	past float64,
	now float64,
) {
	var highest float64
	var function func()

	for _, stage := range p.RisingCrossStages {
		if level_crossing.RisingCross(past, now, stage.level) {
			if stage.level > highest {
				highest = stage.level
				function = stage.function
			}
		}
	}

	if function != nil {
		function()
	}
}
