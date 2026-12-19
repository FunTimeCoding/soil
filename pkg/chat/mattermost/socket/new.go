package socket

import (
	"context"
	"github.com/funtimecoding/soil/pkg/chat/face"
	"github.com/mattermost/mattermost/server/public/model"
)

func New(
	c face.MattermostClient,
	dispatch func(context.Context, *model.WebSocketEvent),
) *Socket {
	return &Socket{client: c, dispatch: dispatch}
}
