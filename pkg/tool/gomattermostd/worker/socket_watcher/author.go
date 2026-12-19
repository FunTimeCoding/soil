package socket_watcher

import (
	"context"
	"github.com/funtimecoding/soil/pkg/chat/mattermost/types/user_query"
	"github.com/funtimecoding/soil/pkg/peer"
	"github.com/mattermost/mattermost/server/public/model"
)

func (w *Watcher) author(
	x context.Context,
	identifier string,
) string {
	result, e := peer.Guarded(
		x,
		w.guard,
		func(y context.Context) (*model.User, error) {
			return w.client.User(y, user_query.New().Identifier(identifier))
		},
	)

	if e != nil {
		return identifier
	}

	return result.Username
}
