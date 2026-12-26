package open_identity_session

import "github.com/funtimecoding/soil/pkg/tool/gogated/model/stored_request"

func New(r *stored_request.Request) *Session {
	return &Session{Request: *r}
}
