package flow_tester

import "github.com/funtimecoding/soil/pkg/web/requester/request"

func (o *Tester) Target(path string) *request.Request {
	return o.server.Served().Target(path)
}
