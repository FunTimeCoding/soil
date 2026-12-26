package refresh_token

import "github.com/funtimecoding/soil/pkg/tool/gogated/model/stored_request"

func New(
	r *stored_request.Request,
	authenticationSession string,
) *RefreshToken {
	return &RefreshToken{
		Request:               *r,
		AuthenticationSession: authenticationSession,
	}
}
