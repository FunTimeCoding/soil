package example

import (
	"context"
	"github.com/funtimecoding/soil/pkg/argument"
	"github.com/funtimecoding/soil/pkg/chat/constant"
	"github.com/funtimecoding/soil/pkg/chat/mattermost"
	"github.com/funtimecoding/soil/pkg/chat/mattermost/types/channel_query"
	"github.com/funtimecoding/soil/pkg/console"
	timeConstant "github.com/funtimecoding/soil/pkg/time/constant"
)

func Latest(x context.Context) {
	a := argument.NewSimple("mattermost-latest")
	a.ParseSimple()
	channel := a.RequiredPositional(0, "CHANNEL")
	m := mattermost.NewEnvironment(mattermost.WithVerbose(false))
	defer m.Close()
	c := m.MustChannel(x, channel_query.New().Name(channel))
	console.Format("Channel: %s\n", c.Name)
	limit := 10
	posts := m.MustRecentPosts(x, c, limit)
	console.Format("Latest %d posts (%d found)\n", limit, len(posts))

	for _, p := range posts {
		console.Line(p.Format(constant.MattermostFormat))
		console.Format("  Time: %s\n", p.Create.Format(timeConstant.DateMinute))
	}
}
