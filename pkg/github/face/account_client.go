package face

import (
	"context"
	"github.com/funtimecoding/soil/pkg/github/user"
	"github.com/google/go-github/v94/github"
)

type AccountClient interface {
	MustUser(x context.Context) *user.User
	Notifications(x context.Context) ([]*github.Notification, error)
	Organizations(
		x context.Context,
		user string,
	) ([]*github.Organization, error)
	User(x context.Context) (*user.User, error)
}
