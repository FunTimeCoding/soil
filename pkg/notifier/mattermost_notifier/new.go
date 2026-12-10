package mattermost_notifier

import (
	"context"
	"github.com/funtimecoding/soil/pkg/chat/face"
)

func New(
	m face.MattermostClient,
	channel string,
	prefix string,
) *Notifier {
	h := m.MustTeamChannel(context.Background(), channel)

	return &Notifier{mattermost: m, channel: h, prefix: prefix}
}
