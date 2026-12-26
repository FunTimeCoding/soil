package stage_trigger

import "github.com/funtimecoding/soil/pkg/math/level_crossing"

func (p *Trigger) checkFallingReach(
	past float64,
	now float64,
) {
	lowest := p.highestKnown
	var function func()

	for _, stage := range p.FallingReachStages {
		if level_crossing.FallingReach(past, now, stage.level) {
			if stage.level <= lowest {
				lowest = stage.level
				function = stage.function
			}
		}
	}

	if function != nil {
		function()
	}
}
