package example

import (
	"context"
	"errors"
	"github.com/funtimecoding/soil/pkg/argument"
	"github.com/funtimecoding/soil/pkg/chat/mattermost"
	"github.com/funtimecoding/soil/pkg/console"
	"github.com/mattermost/mattermost/server/public/model"
)

func DeleteTwice() {
	a := argument.NewSimple("mattermost-delete-twice")
	a.ParseSimple()
	channel := a.RequiredPositional(0, "CHANNEL")
	m := mattermost.NewEnvironment(mattermost.WithVerbose(false))
	x := context.Background()
	defer m.Close()
	c := m.MustTeamChannel(x, channel)
	p := m.MustPostSimple(x, c, "delete-twice probe")
	m.MustDeletePost(x, p)
	e := m.DeletePost(x, p)
	console.Format("Second delete error: %v\n", e)

	if f, okay := errors.AsType[*model.AppError](e); okay {
		console.Format("AppError identifier %s status %d\n", f.Id, f.StatusCode)
	}
}
