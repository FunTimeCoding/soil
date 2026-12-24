package decision_page

import (
	"github.com/funtimecoding/soil/pkg/tool/goclauded/constant"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/store/decision"
)

func standing(d *decision.Decision) string {
	if d.ClearLine == "" {
		if d.State == constant.StateOpen {
			return "waiting on you"
		}

		return "waiting on me"
	}

	if d.Resolution == constant.ResolutionDefault {
		return "closed on my default"
	}

	return "closed on your input"
}
