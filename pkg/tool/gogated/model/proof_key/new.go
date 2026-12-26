package proof_key

import "github.com/funtimecoding/soil/pkg/tool/gogated/model/stored_request"

func New(r *stored_request.Request) *Key {
	return &Key{Request: *r}
}
