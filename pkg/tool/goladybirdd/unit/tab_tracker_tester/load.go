package tab_tracker_tester

import (
	browserConstant "github.com/funtimecoding/soil/pkg/browser/constant"
	"github.com/funtimecoding/soil/pkg/browser/ladybird/types/message"
	"github.com/funtimecoding/soil/pkg/notation"
)

func Load(
	context string,
	locator string,
) *message.Reply {
	return message.NewEvent(
		browserConstant.LadybirdLoadEvent,
		notation.Encode(
			map[string]any{"context": context, "url": locator},
			false,
		),
	)
}
