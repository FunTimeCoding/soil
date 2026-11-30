package service_tester

import "github.com/funtimecoding/soil/pkg/generative/model_context_client"

func (o *Tester) Tools() *model_context_client.Client {
	o.t.Helper()

	return o.Served().Connect(o.t)
}
