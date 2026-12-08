package example

import (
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
	defer m.Close()
	c := m.MustTeamChannel(channel)
	p := m.MustPostSimple(c, "delete-twice probe")
	m.MustDeletePost(p)
	e := m.DeletePost(p)
	console.Format("Second delete error: %v\n", e)

	if f, okay := errors.AsType[*model.AppError](e); okay {
		console.Format("AppError identifier %s status %d\n", f.Id, f.StatusCode)
	}
}
