package user_map

import (
	"github.com/funtimecoding/soil/pkg/face"
	"github.com/mattermost/mattermost/server/public/model"
)

type Map struct {
	users         map[string]*model.User
	identifiers   map[string]string
	usernames     map[string]string
	administrator []string
	userAlias     face.StringAlias
}
