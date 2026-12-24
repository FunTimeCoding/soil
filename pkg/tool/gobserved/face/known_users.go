package face

import (
	"context"
	"github.com/funtimecoding/soil/pkg/web/authorization/signed_user"
)

type KnownUsers interface {
	Record(x context.Context, u *signed_user.User) error
	Names(x context.Context, subjects ...string) (map[string]string, error)
}
