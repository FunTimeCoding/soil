package topic_runner

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"time"
)

func (r *Runner) processChannel(
	x context.Context,
	name string,
) error {
	r.mutex.RLock()
	c, okay := r.channelCache[name]
	lastMilli := r.lastCheckMillisecond[name]
	r.mutex.RUnlock()

	if !okay {
		return not_found.New("channel", name)
	}

	posts, e := r.client.Posts(x, c, time.UnixMilli(lastMilli))

	if e != nil {
		return e
	}

	r.mutex.Lock()
	r.lastCheckMillisecond[name] = nowMilli()
	r.mutex.Unlock()
	relevant := findRelevantPosts(posts, r.configuration.Topics)

	if len(relevant) == 0 {
		return nil
	}

	message := buildNotification(relevant, name, r.username)

	if message == "" {
		return nil
	}

	if _, f := r.client.PostSimple(x, r.notifyChannel, message); f != nil {
		return f
	}

	r.logger.Structured(
		"channel_notify",
		"channel",
		name,
		"count",
		len(relevant),
	)

	return nil
}
