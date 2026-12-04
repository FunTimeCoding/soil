package guard

import (
	"github.com/funtimecoding/soil/pkg/web/authorization/signed_user"
	"github.com/funtimecoding/soil/pkg/web/guard/user_key"
	"net/http"
)

func User(q *http.Request) *signed_user.User {
	u, _ := q.Context().Value(user_key.Key{}).(*signed_user.User)

	return u
}
