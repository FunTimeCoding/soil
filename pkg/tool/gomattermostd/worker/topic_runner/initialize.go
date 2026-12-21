package topic_runner

import (
	"context"
	"github.com/funtimecoding/soil/pkg/chat/mattermost/types/channel_query"
)

func (r *Runner) initialize(x context.Context) error {
	r.mutex.Lock()
	defer r.mutex.Unlock()

	if r.initialized {
		return nil
	}

	username := r.configuration.Username

	if username == "" {
		me, e := r.client.Me(x)

		if e != nil {
			return e
		}

		username = me.Username
	}

	name := r.configuration.NotificationChannel

	if name == "" {
		name = "town-square"
	}

	channel, e := r.client.Channel(x, channel_query.New().Name(name))

	if e != nil {
		return e
	}

	r.username = username
	r.notifyChannel = channel
	now := nowMilli()

	for _, c := range r.configuration.Channels {
		r.lastCheckMillisecond[c] = now
	}

	r.initialized = true
	r.logger.Structured(
		"monitor_initialize",
		"username",
		r.username,
		"notify_channel",
		r.notifyChannel.Name,
	)

	return nil
}
