package socket_watcher

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gomattermostd/constant"
	"github.com/mattermost/mattermost/server/public/model"
)

func (w *Watcher) Dispatch(
	x context.Context,
	v *model.WebSocketEvent,
) {
	y := context.WithoutCancel(x)

	switch v.EventType() {
	case model.WebsocketEventPosted:
		w.recordPost(y, v)
	case model.WebsocketEventReactionAdded:
		w.recordReaction(y, v, constant.ReactionAddedEvent)
	case model.WebsocketEventReactionRemoved:
		w.recordReaction(y, v, constant.ReactionRemovedEvent)
	default:
	}
}
