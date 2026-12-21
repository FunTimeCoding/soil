package tab_tracker_tester

import (
	browserConstant "github.com/funtimecoding/soil/pkg/browser/constant"
	"github.com/funtimecoding/soil/pkg/browser/ladybird/types/message"
	"github.com/funtimecoding/soil/pkg/notation"
)

func Destroyed(context string) *message.Reply {
	return message.NewEvent(
		browserConstant.LadybirdDestroyedEvent,
		notation.Encode(map[string]any{"context": context}, false),
	)
}
