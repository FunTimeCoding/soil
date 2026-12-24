package flow_tester

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/gogated/types/register_client"
)

func (o *Tester) DaemonClient(
	name string,
	redirectLocator string,
	audiences ...string,
) *register_client.Response {
	o.t.Helper()
	var redirectLocators []string

	if redirectLocator != "" {
		redirectLocators = []string{redirectLocator}
	}

	result, e := o.server.Service().RegisterClient(
		o.t.Context(),
		register_client.NewFleetRequest(name, redirectLocators, audiences, nil),
	)
	assert.NoError(o.t, e)

	return result
}
