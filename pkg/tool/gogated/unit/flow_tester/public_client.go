package flow_tester

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/gogated/types/register_client"
)

func (o *Tester) PublicClient(
	name string,
	redirectLocator string,
	audiences ...string,
) *register_client.Response {
	o.t.Helper()
	result, e := o.server.Service().RegisterClient(
		register_client.NewFleetRequest(
			name,
			[]string{redirectLocator},
			audiences,
			nil,
		).WithPublic(),
	)
	assert.FatalOnError(o.t, e)

	return result
}
