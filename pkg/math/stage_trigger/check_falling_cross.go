package stage_trigger

import "github.com/funtimecoding/soil/pkg/math/level_crossing"

func (p *Trigger) checkFallingCross(
	past float64,
	now float64,
) {
	lowest := p.highestKnown + 1.0
	var function func()

	for _, stage := range p.FallingCrossStages {
		if level_crossing.FallingCross(past, now, stage.level) {
			if stage.level < lowest {
				lowest = stage.level
				function = stage.function
			}
		}
	}

	if function != nil {
		function()
	}
}
