package example

import (
	"context"
	"github.com/funtimecoding/soil/pkg/argument"
	"github.com/funtimecoding/soil/pkg/chat/mattermost"
	"github.com/funtimecoding/soil/pkg/chat/mattermost/types/channel_query"
	"github.com/funtimecoding/soil/pkg/console"
	"github.com/funtimecoding/soil/pkg/errors"
	timeConstant "github.com/funtimecoding/soil/pkg/time/constant"
	"time"
)

func Posts(x context.Context) {
	a := argument.NewSimple("mattermost-since")
	a.ParseSimple()
	channel := a.RequiredPositional(0, "CHANNEL")
	since := a.RequiredPositional(1, "SINCE")
	m := mattermost.NewEnvironment(mattermost.WithVerbose(false))
	defer m.Close()
	c := m.MustChannel(x, channel_query.New().Name(channel))
	console.Format("Channel: %s\n", c.Name)
	t, e := time.ParseInLocation(
		timeConstant.DateMinute,
		since,
		time.Now().Location(),
	)
	errors.PanicOnError(e)
	posts := m.MustPosts(x, c, t)
	roots := 0
	replies := 0

	for _, p := range posts {
		if p.Raw.RootId == "" {
			roots++
		} else {
			replies++
		}
	}

	console.Format(
		"Since %s: %d posts, %d roots, %d replies\n",
		since,
		len(posts),
		roots,
		replies,
	)

	for _, p := range posts {
		console.Format(
			"  %s %s root=%v files=%d: %.60s\n",
			p.Create.Format(timeConstant.DateMinute),
			p.User.Username,
			p.Raw.RootId == "",
			len(p.Raw.FileIds),
			p.Message,
		)
	}
}
