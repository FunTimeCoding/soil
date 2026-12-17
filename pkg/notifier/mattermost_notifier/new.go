package mattermost_notifier

import (
	"context"
	"github.com/funtimecoding/soil/pkg/chat/face"
	"github.com/funtimecoding/soil/pkg/chat/mattermost/types/channel_query"
)

func New(
	m face.MattermostClient,
	channel string,
	prefix string,
) *Notifier {
	h := m.MustChannel(context.Background(), channel_query.New().Name(channel))

	return &Notifier{mattermost: m, channel: h, prefix: prefix}
}
