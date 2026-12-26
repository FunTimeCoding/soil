package access_token

import "github.com/funtimecoding/soil/pkg/tool/gogated/model/stored_request"

func New(r *stored_request.Request) *AccessToken {
	return &AccessToken{Request: *r}
}
