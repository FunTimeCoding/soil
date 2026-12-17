package example

import (
	"context"
	"github.com/funtimecoding/soil/pkg/chat/mattermost"
	"github.com/funtimecoding/soil/pkg/console"
)

func Team(x context.Context) {
	m := mattermost.NewEnvironment()
	defer m.Close()

	for _, t := range m.MustTeams(x, m.MustMe(x).Id) {
		console.Format("Team: %s %s\n", t.Id, t.Name)
	}
}
