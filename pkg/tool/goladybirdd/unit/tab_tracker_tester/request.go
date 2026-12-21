package tab_tracker_tester

import (
	browserConstant "github.com/funtimecoding/soil/pkg/browser/constant"
	"github.com/funtimecoding/soil/pkg/browser/ladybird/types/message"
	"github.com/funtimecoding/soil/pkg/notation"
)

func Request(
	context string,
	locator string,
	blocked bool,
) *message.Reply {
	return message.NewEvent(
		browserConstant.LadybirdRequestEvent,
		notation.Encode(
			map[string]any{
				"context":   context,
				"isBlocked": blocked,
				"request":   map[string]any{"request": "r1", "url": locator},
			},
			false,
		),
	)
}
