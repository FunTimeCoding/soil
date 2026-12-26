package authorization_code

import "github.com/funtimecoding/soil/pkg/tool/gogated/model/stored_request"

func New(r *stored_request.Request) *AuthorizationCode {
	return &AuthorizationCode{Request: *r}
}
