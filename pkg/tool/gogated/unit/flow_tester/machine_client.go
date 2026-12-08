package flow_tester

import "github.com/funtimecoding/soil/pkg/tool/gogated/types/register_client"

func (o *Tester) MachineClient(
	name string,
	audiences ...string,
) *register_client.Response {
	o.t.Helper()

	return o.DaemonClient(name, "", audiences...)
}
