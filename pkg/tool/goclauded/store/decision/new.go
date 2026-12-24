package decision

import (
	"github.com/funtimecoding/soil/pkg/tool/goclauded/constant"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/store/decision_choice"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/store/decision_frame"
)

func New(
	session string,
	prompt string,
	defaultAction string,
	choices []*decision_choice.Choice,
	frames []*decision_frame.Frame,
) *Decision {
	return &Decision{
		Session:       session,
		Prompt:        prompt,
		DefaultAction: defaultAction,
		State:         constant.StateOpen,
		Choices:       choices,
		Frames:        frames,
	}
}
