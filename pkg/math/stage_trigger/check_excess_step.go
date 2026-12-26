package stage_trigger

import "github.com/funtimecoding/soil/pkg/math"

func (p *Trigger) checkExcessStep(
	past float64,
	now float64,
) {
	for _, stage := range p.ExcessStepStages {
		if stage.full != 0 {
			if math.CrossedExcessStep(
				past,
				now,
				stage.full,
				stage.percent,
			) {
				if stage.function != nil {
					stage.function()
				}
			}
		}
	}
}
