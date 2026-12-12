package face

import (
	"context"
	"github.com/funtimecoding/soil/pkg/web/authorization/signed_user"
)

type UserDetail interface {
	UserDetail(
		x context.Context,
		token string,
	) (*signed_user.User, error)
}
