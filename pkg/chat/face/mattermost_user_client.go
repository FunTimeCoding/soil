package face

import (
	"context"
	"github.com/funtimecoding/soil/pkg/chat/mattermost/types/user_query"
	"github.com/funtimecoding/soil/pkg/chat/mattermost/user_map"
	"github.com/mattermost/mattermost/server/public/model"
)

type MattermostUserClient interface {
	Me(x context.Context) (*model.User, error)
	MustMe(x context.Context) *model.User
	MustUser(
		x context.Context,
		q *user_query.Query,
	) *model.User
	SearchUsers(
		x context.Context,
		t *model.Team,
		query string,
		limit int,
	) ([]*model.User, error)
	User(
		x context.Context,
		q *user_query.Query,
	) (*model.User, error)
	UserMap() *user_map.Map
	Users(
		x context.Context,
		page int,
		pageSize int,
	) ([]*model.User, error)
}
