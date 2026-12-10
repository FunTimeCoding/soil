package example

import (
	"context"
	"github.com/funtimecoding/soil/pkg/chat/mattermost"
	"github.com/funtimecoding/soil/pkg/console"
)

func Team() {
	m := mattermost.NewEnvironment()
	x := context.Background()
	defer m.Close()

	for _, t := range m.MustTeams(x, m.MustMe(x).Id) {
		console.Format("Team: %s %s\n", t.Id, t.Name)
	}
}
