package relying_server

import (
	"github.com/funtimecoding/soil/pkg/web/authorization/signed_user"
	"net/http"
)

func (s *Server) Cookie(u *signed_user.User) *http.Cookie {
	return s.client.UserCookie(u)
}
