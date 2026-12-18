package user_map

import (
	"github.com/funtimecoding/soil/pkg/face"
	"github.com/mattermost/mattermost/server/public/model"
)

func New(
	userAlias face.StringAlias,
	administrator []string,
) *Map {
	return &Map{
		users:         make(map[string]*model.User),
		identifiers:   make(map[string]string),
		usernames:     make(map[string]string),
		administrator: administrator,
		userAlias:     userAlias,
	}
}
