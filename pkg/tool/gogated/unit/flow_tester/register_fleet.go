package flow_tester

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/gogated/types/register_client"
)

func (o *Tester) RegisterFleet(redirectLocator string) *register_client.Response {
	o.t.Helper()
	result, e := o.server.Service().RegisterClient(
		o.t.Context(),
		register_client.NewFleetRequest("", []string{redirectLocator}, nil, nil),
	)
	assert.NoError(o.t, e)

	return result
}
