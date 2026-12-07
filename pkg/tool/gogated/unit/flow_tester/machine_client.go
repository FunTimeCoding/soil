package flow_tester

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/gogated/types/register_client"
)

func (o *Tester) MachineClient(
	name string,
	audiences ...string,
) *register_client.Response {
	o.t.Helper()
	result, e := o.server.Service().RegisterMachineClient(name, audiences)
	assert.FatalOnError(o.t, e)

	return result
}
