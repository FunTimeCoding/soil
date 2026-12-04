package guard

import (
	"context"
	"github.com/funtimecoding/soil/pkg/web/authorization/signed_user"
	"github.com/funtimecoding/soil/pkg/web/guard/user_key"
	"net/http"
)

func WithUser(
	q *http.Request,
	u *signed_user.User,
) *http.Request {
	return WithSubject(
		q.WithContext(context.WithValue(q.Context(), user_key.Key{}, u)),
		u.Subject,
	)
}
